package rabbitmq

import (
	"context"
	"errors"
	"fmt"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"

	"github.com/Retry33/software-design/vyshmarket/internal/platform/outbox"
	"github.com/Retry33/software-design/vyshmarket/internal/platform/worker"
)

type publisher struct {
	channel  *amqp.Channel
	queue    string
	confirms <-chan amqp.Confirmation
	returns  <-chan amqp.Return
}

func PublishOutbox(ctx context.Context, url, queue string, store outbox.Repository) error {
	return session(ctx, url, queue, func(ch *amqp.Channel) error {
		if err := ch.Confirm(false); err != nil {
			return err
		}
		p := &publisher{
			channel: ch, queue: queue,
			confirms: ch.NotifyPublish(make(chan amqp.Confirmation, 1)),
			returns:  ch.NotifyReturn(make(chan amqp.Return, 1)),
		}
		return worker.Poll(ctx, outbox.NewRelay(store, p).SendNext)
	})
}

func (p *publisher) Publish(ctx context.Context, id string, payload []byte) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	err := p.channel.PublishWithContext(ctx, "", p.queue, true, false, amqp.Publishing{
		ContentType:  "application/json",
		DeliveryMode: amqp.Persistent,
		MessageId:    id,
		Body:         payload,
	})
	if err != nil {
		return err
	}
	return p.waitForConfirm(ctx)
}

func (p *publisher) waitForConfirm(ctx context.Context) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case c, ok := <-p.confirms:
		if !ok || !c.Ack {
			return errors.New("publication not confirmed")
		}
	}
	select {
	case returned := <-p.returns:
		return fmt.Errorf("message returned: %s", returned.ReplyText)
	default:
		return nil
	}
}
