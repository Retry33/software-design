package application_test

import (
	"context"
	"fmt"

	"github.com/Retry33/software-design/vyshmarket/internal/payments/application"
	"github.com/Retry33/software-design/vyshmarket/internal/payments/domain"
)

type fakeStore struct {
	account     *domain.Account
	payment     domain.Payment
	result      domain.PaymentStatus
	lockErr     error
	saveErr     error
	completeErr error
}

func (s *fakeStore) CreateAccount(_ context.Context, account *domain.Account) error {
	if s.account != nil {
		return domain.ErrAccountExists
	}
	s.account = account
	return nil
}

func (s *fakeStore) AccountByUser(_ context.Context, id domain.UserID) (*domain.Account, error) {
	if s.account == nil || s.account.UserID() != id {
		return nil, domain.ErrAccountNotFound
	}
	return domain.RestoreAccount(id, s.account.Balance())
}

func (s *fakeStore) ReceivePayment(_ context.Context, payment domain.Payment) error {
	if s.payment.OrderID() != payment.OrderID() {
		s.payment = payment
		s.result = ""
	}
	return nil
}

func (s *fakeStore) InTransaction(_ context.Context, fn func(application.Transaction) error) error {
	tx := *s
	if err := fn(&tx); err != nil {
		return err
	}
	*s = tx
	return nil
}

func (s *fakeStore) LockAccount(ctx context.Context, id domain.UserID) (*domain.Account, error) {
	if s.lockErr != nil {
		return nil, s.lockErr
	}
	return s.AccountByUser(ctx, id)
}

func (s *fakeStore) SaveAccount(_ context.Context, account *domain.Account) error {
	s.account = account
	return s.saveErr
}

func (s *fakeStore) NextPayment(context.Context) (domain.Payment, bool, error) {
	return s.payment, s.payment.OrderID().Value() != "" && s.result == "", nil
}

func (s *fakeStore) CompletePayment(_ context.Context, id domain.OrderID, result domain.PaymentStatus) error {
	if id != s.payment.OrderID() {
		return fmt.Errorf("unexpected order ID: %v", id)
	}
	s.result = result
	return s.completeErr
}
