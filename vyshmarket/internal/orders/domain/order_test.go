package domain_test

import (
	"testing"

	"github.com/Retry33/software-design/vyshmarket/internal/orders/domain"
)

func mustOrder(t *testing.T) *domain.Order {
	t.Helper()
	userID, err := domain.NewUserID("user")
	if err != nil {
		t.Fatal(err)
	}
	amount, err := domain.NewAmount(777)
	if err != nil {
		t.Fatal(err)
	}
	description, err := domain.NewDescription("Мандарин")
	if err != nil {
		t.Fatal(err)
	}
	order, err := domain.NewOrder(domain.GenerateOrderID(), userID, amount, description)
	if err != nil {
		t.Fatal(err)
	}
	return order
}

func TestOrderApplyPayment(t *testing.T) {
	tests := []struct {
		name    string
		success bool
		want    domain.Status
	}{
		{"paid", true, domain.StatusFinished},
		{"declined", false, domain.StatusCancelled},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			order := mustOrder(t)
			if order.Status() != domain.StatusNew {
				t.Fatalf("new order has status %v", order.Status())
			}
			if !order.ApplyPayment(tt.success) || order.Status() != tt.want {
				t.Fatalf("after payment: got %v, want %v", order.Status(), tt.want)
			}
			for _, success := range []bool{tt.success, !tt.success} {
				if order.ApplyPayment(success) || order.Status() != tt.want {
					t.Fatalf("replayed result %v changed terminal status", success)
				}
			}
		})
	}
}

func TestRestoreOrder(t *testing.T) {
	original := mustOrder(t)
	for _, status := range []domain.Status{domain.StatusNew, domain.StatusFinished, domain.StatusCancelled} {
		got, err := domain.RestoreOrder(original.ID(), original.UserID(), original.Amount(), original.Description(), status)
		if err != nil {
			t.Fatal(err)
		}
		if got.ID() != original.ID() || got.UserID() != original.UserID() || got.Amount() != original.Amount() || got.Description() != original.Description() || got.Status() != status {
			t.Errorf("RestoreOrder: unexpected order %v", got)
		}
	}
}
