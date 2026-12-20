package domain_test

import (
	"errors"
	"testing"

	"github.com/Retry33/software-design/vyshmarket/internal/orders/domain"
)

func TestOrderRejectsInvalidState(t *testing.T) {
	o := mustOrder(t)
	tests := []struct {
		name        string
		id          domain.OrderID
		user        domain.UserID
		amount      domain.Amount
		description domain.Description
		status      domain.Status
		want        error
	}{
		{"order ID", domain.OrderID{}, o.UserID(), o.Amount(), o.Description(), o.Status(), domain.ErrInvalidOrderID},
		{"user ID", o.ID(), domain.UserID{}, o.Amount(), o.Description(), o.Status(), domain.ErrInvalidUserID},
		{"amount", o.ID(), o.UserID(), domain.Amount{}, o.Description(), o.Status(), domain.ErrInvalidAmount},
		{"description", o.ID(), o.UserID(), o.Amount(), domain.Description{}, o.Status(), domain.ErrInvalidDescription},
		{"status", o.ID(), o.UserID(), o.Amount(), o.Description(), "PAID", domain.ErrInvalidStatus},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			order, err := domain.RestoreOrder(tt.id, tt.user, tt.amount, tt.description, tt.status)
			if order != nil || !errors.Is(err, tt.want) {
				t.Fatalf("RestoreOrder: got %v, %v, want nil, %v", order, err, tt.want)
			}
		})
	}
}
