package messaging_test

import (
	"context"
	"errors"
	"testing"

	"github.com/Retry33/software-design/vyshmarket/internal/contracts"
	"github.com/Retry33/software-design/vyshmarket/internal/payments/adapters/messaging"
	"github.com/Retry33/software-design/vyshmarket/internal/payments/application"
	"github.com/Retry33/software-design/vyshmarket/internal/payments/domain"
)

type inboxSpy struct {
	application.Store
	got domain.Payment
	err error
}

func (s *inboxSpy) ReceivePayment(_ context.Context, payment domain.Payment) error {
	s.got = payment
	return s.err
}

const orderID = "9ae194eb-84e3-439d-8fe1-708ed958ccaa"
const payload = `{"order_id":"` + orderID + `","user_id":"student","amount":450}`

func TestConsumerSavesRequestToInbox(t *testing.T) {
	spy := &inboxSpy{}
	consumer := messaging.NewConsumer(application.NewService(spy))
	if err := consumer.Handle(t.Context(), []byte(payload)); err != nil {
		t.Fatal(err)
	}
	p := spy.got
	if p.OrderID().Value() != orderID || p.UserID().Value() != "student" || p.Amount().Value() != 450 {
		t.Fatalf("unexpected payment: %v", p)
	}
}

func TestConsumerRejectsInvalidMessagesBeforeInbox(t *testing.T) {
	spy := &inboxSpy{}
	consumer := messaging.NewConsumer(application.NewService(spy))
	invalid := []string{
		"{",
		`{"user_id":"u","amount":1}`,
		`{"order_id":"` + orderID + `","amount":1}`,
		`{"order_id":"` + orderID + `","user_id":"u","amount":-1}`,
	}
	for _, payload := range invalid {
		if err := consumer.Handle(t.Context(), []byte(payload)); !errors.Is(err, contracts.ErrInvalidMessage) {
			t.Errorf("Handle(%q): %v", payload, err)
		}
	}
	if spy.got != (domain.Payment{}) {
		t.Fatal("invalid message reached inbox")
	}
}

func TestConsumerPropagatesTemporaryError(t *testing.T) {
	spy := &inboxSpy{err: errors.New("database unavailable")}
	consumer := messaging.NewConsumer(application.NewService(spy))
	if err := consumer.Handle(t.Context(), []byte(payload)); !errors.Is(err, spy.err) || errors.Is(err, contracts.ErrInvalidMessage) {
		t.Fatalf("Handle: %v", err)
	}
}
