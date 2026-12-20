package rabbitmq

import (
	"context"
	"errors"
	"fmt"
	"testing"

	amqp "github.com/rabbitmq/amqp091-go"

	"github.com/Retry33/software-design/vyshmarket/internal/contracts"
)

type recorder struct {
	action  string
	tag     uint64
	requeue bool
}

func (r *recorder) Ack(tag uint64, multiple bool) error {
	r.action, r.tag = "ack", tag
	return nil
}

func (r *recorder) Reject(tag uint64, requeue bool) error {
	r.action, r.tag, r.requeue = "reject", tag, requeue
	return nil
}

func (r *recorder) Nack(tag uint64, multiple, requeue bool) error {
	r.action, r.tag, r.requeue = "nack", tag, requeue
	return nil
}

func TestDeliveryDisposition(t *testing.T) {
	failure := errors.New("database unavailable")
	for _, tc := range []struct {
		action    string
		handleErr error
		requeue   bool
		wantErr   error
	}{
		{"ack", nil, false, nil},
		{"nack", failure, true, failure},
		{"reject", fmt.Errorf("json: %w", contracts.ErrInvalidMessage), false, nil},
	} {
		t.Run(tc.action, func(t *testing.T) {
			r := &recorder{}
			d := amqp.Delivery{Acknowledger: r, DeliveryTag: 42, Body: []byte("payload")}
			err := process(t.Context(), d, func(_ context.Context, payload []byte) error {
				if r.action != "" || string(payload) != "payload" {
					t.Fatalf("premature acknowledgement or incorrect payload")
				}
				return tc.handleErr
			})
			if !errors.Is(err, tc.wantErr) || r.action != tc.action || r.requeue != tc.requeue || r.tag != 42 {
				t.Fatalf("disposition %+v, error %v", r, err)
			}
		})
	}
}
