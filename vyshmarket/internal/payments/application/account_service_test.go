package application_test

import (
	"errors"
	"math"
	"testing"

	"github.com/Retry33/software-design/vyshmarket/internal/payments/application"
	"github.com/Retry33/software-design/vyshmarket/internal/payments/domain"
)

func newAccountService(t *testing.T, store *fakeStore) *application.Service {
	t.Helper()
	service := application.NewService(store)
	view, err := service.CreateAccount(t.Context(), " student ")
	if err != nil || view != (application.AccountView{UserID: "student", Balance: 0}) {
		t.Fatalf("CreateAccount: %v, %v", view, err)
	}
	return service
}

func TestAccountLifecycle(t *testing.T) {
	ctx := t.Context()
	service := newAccountService(t, &fakeStore{})
	toppedUp, err := service.TopUp(ctx, application.TopUpCommand{UserID: "student", Amount: 250})
	if err != nil || toppedUp.Balance != 250 || toppedUp.UserID != "student" {
		t.Fatalf("TopUp: %v, %v", toppedUp, err)
	}
	if _, err := service.CreateAccount(ctx, "student"); !errors.Is(err, domain.ErrAccountExists) {
		t.Fatalf("duplicate CreateAccount: %v", err)
	}
	balance, err := service.Balance(ctx, "student")
	if err != nil || balance != toppedUp {
		t.Fatalf("Balance: %v, %v", balance, err)
	}
	if _, err := service.Balance(ctx, "other"); !errors.Is(err, domain.ErrAccountNotFound) {
		t.Fatalf("unexpected result for a different account: %v", err)
	}
}

func TestAccountValidation(t *testing.T) {
	ctx := t.Context()
	service := application.NewService(&fakeStore{})
	if _, err := service.CreateAccount(ctx, " "); !errors.Is(err, domain.ErrInvalidUserID) {
		t.Fatalf("CreateAccount: %v", err)
	}
	if _, err := service.Balance(ctx, ""); !errors.Is(err, domain.ErrInvalidUserID) {
		t.Fatalf("Balance: %v", err)
	}
	tests := []struct {
		cmd  application.TopUpCommand
		want error
	}{
		{application.TopUpCommand{UserID: "", Amount: 1}, domain.ErrInvalidUserID},
		{application.TopUpCommand{UserID: "student", Amount: -1}, domain.ErrInvalidAmount},
		{application.TopUpCommand{UserID: "student", Amount: 1}, domain.ErrAccountNotFound},
	}
	for _, tt := range tests {
		if _, err := service.TopUp(ctx, tt.cmd); !errors.Is(err, tt.want) {
			t.Errorf("TopUp(%+v): %v, want %v", tt.cmd, err, tt.want)
		}
	}
}

func TestTopUpRejectsOverflow(t *testing.T) {
	ctx := t.Context()
	store := &fakeStore{}
	service := newAccountService(t, store)
	cmd := application.TopUpCommand{UserID: "student", Amount: math.MaxInt64}
	if _, err := service.TopUp(ctx, cmd); err != nil {
		t.Fatal(err)
	}
	if _, err := service.TopUp(ctx, cmd); !errors.Is(err, domain.ErrBalanceOverflow) {
		t.Fatalf("TopUp: %v", err)
	}
	if store.account.Balance() != math.MaxInt64 {
		t.Fatalf("unexpected balance: %d", store.account.Balance())
	}
}
