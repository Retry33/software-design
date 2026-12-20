package application_test

import (
	"errors"
	"testing"

	"github.com/Retry33/software-design/vyshmarket/internal/payments/application"
	"github.com/Retry33/software-design/vyshmarket/internal/payments/domain"
)

const orderID = "9ae194eb-84e3-439d-8fe1-708ed958ccaa"

func TestPaymentRequestValidation(t *testing.T) {
	store := &fakeStore{}
	service := application.NewService(store)
	tests := []struct {
		cmd  application.RequestPaymentCommand
		want error
	}{
		{application.RequestPaymentCommand{OrderID: "invalid", UserID: "student", Amount: 10}, domain.ErrInvalidOrderID},
		{application.RequestPaymentCommand{OrderID: orderID, Amount: 10}, domain.ErrInvalidUserID},
		{application.RequestPaymentCommand{OrderID: orderID, UserID: "student", Amount: 0}, domain.ErrInvalidAmount},
	}
	for _, tt := range tests {
		if err := service.AcceptPayment(t.Context(), tt.cmd); !errors.Is(err, tt.want) {
			t.Errorf("AcceptPayment(%v): %v, want %v", tt.cmd, err, tt.want)
		}
	}
	if store.payment != (domain.Payment{}) {
		t.Fatal("invalid request reached the inbox")
	}
}

func TestPaymentOutcomes(t *testing.T) {
	tests := []struct {
		name        string
		user        string
		amount      int64
		wantStatus  domain.PaymentStatus
		wantBalance int64
	}{
		{"paid", "student", 150, domain.Paid, 100},
		{"insufficient funds", "student", 300, domain.InsufficientFunds, 250},
		{"no account", "other", 50, domain.AccountMissing, 250},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := t.Context()
			store := &fakeStore{}
			service := newAccountService(t, store)
			if _, err := service.TopUp(ctx, application.TopUpCommand{UserID: "student", Amount: 250}); err != nil {
				t.Fatal(err)
			}
			cmd := application.RequestPaymentCommand{OrderID: orderID, UserID: tt.user, Amount: tt.amount}
			if err := service.AcceptPayment(ctx, cmd); err != nil {
				t.Fatal(err)
			}
			if store.result != "" || store.account.Balance() != 250 {
				t.Fatal("receiving a payment must not process it")
			}
			if ok, err := service.ProcessNext(ctx); err != nil || !ok {
				t.Fatalf("ProcessNext: %t, %v", ok, err)
			}
			if err := service.AcceptPayment(ctx, cmd); err != nil {
				t.Fatal(err)
			}
			if ok, err := service.ProcessNext(ctx); err != nil || ok {
				t.Fatalf("duplicate request: %t, %v", ok, err)
			}
			if store.result != tt.wantStatus || store.account.Balance() != tt.wantBalance {
				t.Fatalf("result = %s, balance = %d", store.result, store.account.Balance())
			}
		})
	}
}

func TestPaymentRetriesAfterTransactionFailure(t *testing.T) {
	failure := errors.New("temporary database failure")
	tests := []struct {
		name  string
		store fakeStore
	}{
		{"account lookup", fakeStore{lockErr: failure}},
		{"balance update", fakeStore{saveErr: failure}},
		{"outbox insert", fakeStore{completeErr: failure}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := t.Context()
			store := tt.store
			user, err := domain.NewUserID("student")
			if err != nil {
				t.Fatal(err)
			}
			store.account, err = domain.RestoreAccount(user, 250)
			if err != nil {
				t.Fatal(err)
			}
			service := application.NewService(&store)
			cmd := application.RequestPaymentCommand{OrderID: orderID, UserID: "student", Amount: 50}
			if err := service.AcceptPayment(ctx, cmd); err != nil {
				t.Fatal(err)
			}
			if ok, err := service.ProcessNext(ctx); !errors.Is(err, failure) || ok {
				t.Fatalf("ProcessNext: %t, %v", ok, err)
			}
			if store.result != "" || store.account.Balance() != 250 {
				t.Fatal("partial transaction after failure")
			}
			store.lockErr, store.saveErr, store.completeErr = nil, nil, nil
			if ok, err := service.ProcessNext(ctx); err != nil || !ok {
				t.Fatalf("retry: %t, %v", ok, err)
			}
			if store.result != domain.Paid || store.account.Balance() != 200 {
				t.Fatalf("result = %s, balance = %d", store.result, store.account.Balance())
			}
		})
	}
}
