package rabbitmq

import (
	"context"
	"testing"

	amqp "github.com/rabbitmq/amqp091-go"
)

func TestPublicationNeedsRoutingAndConfirmation(t *testing.T) {
	for _, tc := range []struct {
		name                           string
		ack, returned, closed, success bool
	}{
		{"routed and confirmed", true, false, false, true},
		{"unroutable but confirmed", true, true, false, false},
		{"nack", false, false, false, false},
		{"connection lost", false, false, true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			confirms := make(chan amqp.Confirmation, 1)
			returns := make(chan amqp.Return, 1)
			if tc.returned {
				returns <- amqp.Return{ReplyText: "NO_ROUTE"}
			}
			if tc.closed {
				close(confirms)
			} else {
				confirms <- amqp.Confirmation{Ack: tc.ack}
			}
			p := publisher{confirms: confirms, returns: returns}
			if err := p.waitForConfirm(t.Context()); (err == nil) != tc.success {
				t.Fatalf("confirmation: %v", err)
			}
		})
	}
}

func TestPublishHonorsCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	p := publisher{}
	if err := p.waitForConfirm(ctx); err != context.Canceled {
		t.Fatalf("got %v, want cancellation", err)
	}
}
