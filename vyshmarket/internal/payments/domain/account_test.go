package domain_test

import (
	"errors"
	"math"
	"testing"

	"github.com/Retry33/software-design/vyshmarket/internal/payments/domain"
)

func TestAccountStartsAtZeroAndAccumulatesTopUps(t *testing.T) {
	user := mustUserID(t, "student")
	account, err := domain.NewAccount(user)
	if err != nil || account.UserID() != user || account.Balance() != 0 {
		t.Fatalf("unexpected new account: %v, %v", account, err)
	}
	for _, value := range []int64{1, 299} {
		if err := account.TopUp(mustMoney(t, value)); err != nil {
			t.Fatal(err)
		}
	}
	if account.Balance() != 300 {
		t.Fatalf("balance = %d, want 300", account.Balance())
	}
}

func TestAccountRejectsNegativeBalance(t *testing.T) {
	if _, err := domain.RestoreAccount(mustUserID(t, "student"), -1); !errors.Is(err, domain.ErrInvalidBalance) {
		t.Fatalf("RestoreAccount: %v", err)
	}
}

func TestTopUpAtInt64Limit(t *testing.T) {
	account := mustAccount(t, "student", math.MaxInt64-1)
	kopeck := mustMoney(t, 1)
	if err := account.TopUp(kopeck); err != nil {
		t.Fatal(err)
	}
	if err := account.TopUp(kopeck); !errors.Is(err, domain.ErrBalanceOverflow) {
		t.Fatalf("TopUp: %v", err)
	}
	if account.Balance() != math.MaxInt64 {
		t.Fatalf("overflow changed balance to %d", account.Balance())
	}
}
