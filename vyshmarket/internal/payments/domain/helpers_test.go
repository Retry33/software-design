package domain_test

import (
	"testing"

	"github.com/Retry33/software-design/vyshmarket/internal/payments/domain"
)

const orderID = "9ae194eb-84e3-439d-8fe1-708ed958ccaa"

func mustUserID(t *testing.T, value string) domain.UserID {
	t.Helper()
	id, err := domain.NewUserID(value)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func mustOrderID(t *testing.T) domain.OrderID {
	t.Helper()
	id, err := domain.NewOrderID(orderID)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func mustMoney(t *testing.T, amount int64) domain.Money {
	t.Helper()
	money, err := domain.NewMoney(amount)
	if err != nil {
		t.Fatal(err)
	}
	return money
}

func mustAccount(t *testing.T, user string, balance int64) *domain.Account {
	t.Helper()
	account, err := domain.RestoreAccount(mustUserID(t, user), balance)
	if err != nil {
		t.Fatal(err)
	}
	return account
}
