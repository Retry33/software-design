package domain_test

import (
	"errors"
	"testing"

	"github.com/Retry33/software-design/vyshmarket/internal/payments/domain"
)

func TestPaymentCharge(t *testing.T) {
	payment, err := domain.NewPayment(mustOrderID(t), mustUserID(t, "student"), mustMoney(t, 300))
	if err != nil {
		t.Fatal(err)
	}
	if payment.OrderID().Value() != orderID || payment.UserID().Value() != "student" || payment.Amount().Value() != 300 {
		t.Fatalf("unexpected payment: %v", payment)
	}
	tests := []struct {
		name        string
		account     *domain.Account
		wantStatus  domain.PaymentStatus
		wantBalance int64
		wantErr     error
	}{
		{"partial debit", mustAccount(t, "student", 450), domain.Paid, 150, nil},
		{"debit entire balance", mustAccount(t, "student", 300), domain.Paid, 0, nil},
		{"one kopeck short", mustAccount(t, "student", 299), domain.InsufficientFunds, 299, nil},
		{"no account", nil, domain.AccountMissing, 0, nil},
		{"different owner", mustAccount(t, "other", 400), "", 400, domain.ErrAccountMismatch},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			status, err := payment.Charge(tt.account)
			if !errors.Is(err, tt.wantErr) || status != tt.wantStatus {
				t.Fatalf("got (%q, %v), want (%q, %v)", status, err, tt.wantStatus, tt.wantErr)
			}
			if tt.account != nil && tt.account.Balance() != tt.wantBalance {
				t.Fatalf("balance = %d, want %d", tt.account.Balance(), tt.wantBalance)
			}
		})
	}
}
