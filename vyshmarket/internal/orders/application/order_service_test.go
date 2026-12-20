package application_test

import (
	"errors"
	"testing"

	"github.com/Retry33/software-design/vyshmarket/internal/orders/application"
	"github.com/Retry33/software-design/vyshmarket/internal/orders/domain"
)

func newService() (*application.Service, *fakeOrders) {
	repo := &fakeOrders{orders: make(map[domain.OrderID]*domain.Order)}
	return application.NewService(repo), repo
}

func mustCreate(t *testing.T, svc *application.Service, user string) application.OrderView {
	t.Helper()
	order, err := svc.Create(t.Context(), application.CreateOrderCommand{
		UserID: user, Amount: 150, Description: " Стикер ",
	})
	if err != nil {
		t.Fatal(err)
	}
	return order
}

func TestCreateAndListOrdersByOwner(t *testing.T) {
	ctx := t.Context()
	svc, repo := newService()
	got := mustCreate(t, svc, " alice ")
	other := mustCreate(t, svc, "bob")
	if got.ID == "" || got.ID == other.ID || len(repo.orders) != 2 {
		t.Fatalf("expected two different order IDs, got %q and %q", got.ID, other.ID)
	}
	want := application.OrderView{ID: got.ID, UserID: "alice", Amount: 150, Description: "Стикер", Status: "NEW"}
	if got != want {
		t.Fatalf("Create: got %+v, want %+v", got, want)
	}
	orders, err := svc.List(ctx, "alice")
	if err != nil || len(orders) != 1 || orders[0] != want {
		t.Fatalf("List: got %+v, %v, want [%+v]", orders, err, want)
	}
	if empty, err := svc.List(ctx, "unknown"); err != nil || empty == nil || len(empty) != 0 {
		t.Fatalf("List: got %#v, %v, want empty slice", empty, err)
	}
	if _, err := svc.Status(ctx, "bob", got.ID); !errors.Is(err, domain.ErrOrderNotFound) {
		t.Fatalf("non-owner status: got %v", err)
	}
}

func TestCompletePaymentIsIdempotent(t *testing.T) {
	for _, tt := range []struct {
		success bool
		want    string
	}{{true, "FINISHED"}, {false, "CANCELLED"}} {
		t.Run(tt.want, func(t *testing.T) {
			ctx := t.Context()
			svc, repo := newService()
			order := mustCreate(t, svc, "alice")
			for _, result := range []bool{tt.success, tt.success, !tt.success} {
				if err := svc.CompletePayment(ctx, order.ID, result); err != nil {
					t.Fatal(err)
				}
			}
			status, err := svc.Status(ctx, "alice", order.ID)
			if err != nil || status.ID != order.ID || status.Status != tt.want || repo.writes != 1 {
				t.Fatalf("Status: got %+v, %v, writes %d, want %s and one write", status, err, repo.writes, tt.want)
			}
		})
	}
}

func TestCreateRejectsInvalidCommandBeforeSaving(t *testing.T) {
	svc, repo := newService()
	for _, tt := range []struct {
		cmd  application.CreateOrderCommand
		want error
	}{
		{application.CreateOrderCommand{UserID: " ", Amount: 100, Description: "x"}, domain.ErrInvalidUserID},
		{application.CreateOrderCommand{UserID: "a", Amount: -1, Description: "x"}, domain.ErrInvalidAmount},
		{application.CreateOrderCommand{UserID: "a", Amount: 1, Description: " "}, domain.ErrInvalidDescription},
	} {
		if _, err := svc.Create(t.Context(), tt.cmd); !errors.Is(err, tt.want) {
			t.Errorf("Create(%+v): got %v, want %v", tt.cmd, err, tt.want)
		}
	}
	if len(repo.orders) != 0 {
		t.Fatal("invalid command saved an order")
	}
}

func TestInvalidIdentifiers(t *testing.T) {
	ctx := t.Context()
	svc, _ := newService()
	id := domain.GenerateOrderID().Value()
	if _, err := svc.List(ctx, ""); !errors.Is(err, domain.ErrInvalidUserID) {
		t.Errorf("List: %v", err)
	}
	if _, err := svc.Status(ctx, "", id); !errors.Is(err, domain.ErrInvalidUserID) {
		t.Errorf("Status: %v", err)
	}
	if _, err := svc.Status(ctx, "alice", "x"); !errors.Is(err, domain.ErrInvalidOrderID) {
		t.Errorf("Status: %v", err)
	}
	if err := svc.CompletePayment(ctx, "x", true); !errors.Is(err, domain.ErrInvalidOrderID) {
		t.Errorf("CompletePayment: %v", err)
	}
	if err := svc.CompletePayment(ctx, id, true); !errors.Is(err, domain.ErrOrderNotFound) {
		t.Errorf("CompletePayment: %v", err)
	}
}

func TestRepositoryFailure(t *testing.T) {
	svc, repo := newService()
	repo.err = errors.New("connection lost")
	cmd := application.CreateOrderCommand{UserID: "alice", Amount: 777, Description: "Тетрадь"}
	if order, err := svc.Create(t.Context(), cmd); !errors.Is(err, repo.err) || order != (application.OrderView{}) {
		t.Fatalf("Create: got %+v, %v", order, err)
	}
	if orders, err := svc.List(t.Context(), "alice"); !errors.Is(err, repo.err) || orders != nil {
		t.Fatalf("List: got %+v, %v", orders, err)
	}
}
