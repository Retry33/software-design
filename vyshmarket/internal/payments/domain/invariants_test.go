package domain_test

import (
	"errors"
	"testing"

	"github.com/Retry33/software-design/vyshmarket/internal/payments/domain"
)

func TestPaymentRejectsUninitializedValues(t *testing.T) {
	id, user, amount := mustOrderID(t), mustUserID(t, "student"), mustMoney(t, 100)
	tests := []struct {
		id    domain.OrderID
		user  domain.UserID
		money domain.Money
		want  error
	}{
		{domain.OrderID{}, user, amount, domain.ErrInvalidOrderID},
		{id, domain.UserID{}, amount, domain.ErrInvalidUserID},
		{id, user, domain.Money{}, domain.ErrInvalidAmount},
	}
	for _, tt := range tests {
		if _, err := domain.NewPayment(tt.id, tt.user, tt.money); !errors.Is(err, tt.want) {
			t.Errorf("got %v, want %v", err, tt.want)
		}
	}
}

func TestInvalidOperationsPreserveBalance(t *testing.T) {
	if _, err := domain.NewAccount(domain.UserID{}); !errors.Is(err, domain.ErrInvalidUserID) {
		t.Fatalf("NewAccount: %v", err)
	}
	var empty domain.Account
	if err := empty.TopUp(mustMoney(t, 1)); !errors.Is(err, domain.ErrInvalidUserID) {
		t.Fatalf("empty account TopUp: %v", err)
	}
	account := mustAccount(t, "student", 500)
	if err := account.TopUp(domain.Money{}); !errors.Is(err, domain.ErrInvalidAmount) {
		t.Fatalf("TopUp: %v", err)
	}
	var payment domain.Payment
	if _, err := payment.Charge(account); !errors.Is(err, domain.ErrInvalidOrderID) {
		t.Fatalf("Charge: %v", err)
	}
	if account.Balance() != 500 {
		t.Fatalf("invalid operations changed balance to %d", account.Balance())
	}
}
