package messaging_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"testing"

	"github.com/Retry33/software-design/vyshmarket/internal/contracts"
	"github.com/Retry33/software-design/vyshmarket/internal/orders/adapters/messaging"
	"github.com/Retry33/software-design/vyshmarket/internal/orders/application"
	"github.com/Retry33/software-design/vyshmarket/internal/orders/domain"
)

type fakeOrders struct {
	application.OrderRepository
	order  *domain.Order
	writes int
	err    error
}

func (f *fakeOrders) CreateWithPayment(_ context.Context, o *domain.Order) error {
	f.order = o
	return nil
}

func (f *fakeOrders) Update(_ context.Context, id domain.OrderID, apply func(*domain.Order) bool) error {
	if f.err != nil {
		return f.err
	}
	if id != f.order.ID() {
		return domain.ErrOrderNotFound
	}
	if apply(f.order) {
		f.writes++
	}
	return nil
}

func newConsumer(t *testing.T) (*messaging.Consumer, *fakeOrders) {
	t.Helper()
	repo := &fakeOrders{}
	service := application.NewService(repo)
	if _, err := service.Create(t.Context(), application.CreateOrderCommand{UserID: "user", Amount: 10, Description: "x"}); err != nil {
		t.Fatal(err)
	}
	return messaging.NewConsumer(service), repo
}

func TestPaymentCompleted(t *testing.T) {
	for _, tt := range []struct {
		success bool
		want    domain.Status
	}{{true, domain.StatusFinished}, {false, domain.StatusCancelled}} {
		t.Run(string(tt.want), func(t *testing.T) {
			consumer, repo := newConsumer(t)
			payload, err := json.Marshal(contracts.PaymentCompleted{OrderID: repo.order.ID().Value(), Success: tt.success})
			if err != nil {
				t.Fatal(err)
			}
			for range 2 {
				if err := consumer.Handle(t.Context(), payload); err != nil {
					t.Fatal(err)
				}
			}
			if repo.order.Status() != tt.want || repo.writes != 1 {
				t.Fatalf("got %s, writes %d, want %s and one write", repo.order.Status(), repo.writes, tt.want)
			}
		})
	}
}

func TestMalformedResultCannotCancelOrder(t *testing.T) {
	consumer, repo := newConsumer(t)
	id := repo.order.ID().Value()
	for _, payload := range []string{
		"{",
		`{"success":false}`,
		`{"order_id":"bad","success":true}`,
		fmt.Sprintf(`{"order_id":%q,"success":false}`, domain.GenerateOrderID().Value()),
		fmt.Sprintf(`{"order_id":%q}`, id),
		fmt.Sprintf(`{"order_id":%q,"success":null}`, id),
		fmt.Sprintf(`{"order_id":%q,"success":"false"}`, id),
	} {
		err := consumer.Handle(t.Context(), []byte(payload))
		if !errors.Is(err, contracts.ErrInvalidMessage) || repo.order.Status() != domain.StatusNew {
			t.Errorf("Handle(%s): %v, order status %s", payload, err, repo.order.Status())
		}
	}
}

func TestTemporaryFailureCanBeRetried(t *testing.T) {
	consumer, repo := newConsumer(t)
	payload := fmt.Appendf(nil, `{"order_id":%q,"success":true}`, repo.order.ID().Value())
	repo.err = errors.New("connection lost")
	if err := consumer.Handle(t.Context(), payload); !errors.Is(err, repo.err) || repo.writes != 0 {
		t.Fatalf("Handle: %v, writes: %d", err, repo.writes)
	}
	repo.err = nil
	if err := consumer.Handle(t.Context(), payload); err != nil || repo.writes != 1 {
		t.Fatalf("retry: %v, writes: %d", err, repo.writes)
	}
}
