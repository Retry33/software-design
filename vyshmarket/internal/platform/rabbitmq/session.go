package rabbitmq

import (
	"context"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

func session(ctx context.Context, url, queue string, run func(*amqp.Channel) error) error {
	conn, err := amqp.DialConfig(url, amqp.Config{Heartbeat: 10 * time.Second, Dial: amqp.DefaultDial(5 * time.Second)})
	if err != nil {
		return err
	}
	closeConnection := func() { conn.CloseDeadline(time.Now().Add(time.Second)) }
	stop := context.AfterFunc(ctx, closeConnection)
	defer func() {
		if stop() {
			closeConnection()
		}
	}()

	channel, err := conn.Channel()
	if err != nil {
		return err
	}
	if _, err = channel.QueueDeclare(queue, true, false, false, false, nil); err != nil {
		return err
	}
	return run(channel)
}
