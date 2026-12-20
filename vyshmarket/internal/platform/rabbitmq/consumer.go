package rabbitmq

import (
	"context"
	"errors"
	"log/slog"

	amqp "github.com/rabbitmq/amqp091-go"

	"github.com/Retry33/software-design/vyshmarket/internal/contracts"
)

type Handler func(context.Context, []byte) error

func Consume(ctx context.Context, url, queue string, handle Handler) error {
	return session(ctx, url, queue, func(ch *amqp.Channel) error {
		if err := ch.Qos(16, 0, false); err != nil {
			return err
		}
		deliveries, err := ch.ConsumeWithContext(ctx, queue, "", false, false, false, false, nil)
		if err != nil {
			return err
		}
		for d := range deliveries {
			if err := process(ctx, d, handle); err != nil {
				return err
			}
		}
		return errors.New("delivery channel closed")
	})
}

func process(ctx context.Context, d amqp.Delivery, handle Handler) error {
	err := handle(ctx, d.Body)
	if errors.Is(err, contracts.ErrInvalidMessage) {
		slog.Warn("discarding invalid message", "id", d.MessageId, "error", err)
		return d.Reject(false)
	}
	if err != nil {
		return errors.Join(err, d.Nack(false, true))
	}
	return d.Ack(false)
}
