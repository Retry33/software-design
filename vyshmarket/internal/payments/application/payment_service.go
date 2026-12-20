package application

import (
	"context"
	"errors"

	"github.com/Retry33/software-design/vyshmarket/internal/payments/domain"
)

func (s *Service) AcceptPayment(ctx context.Context, cmd RequestPaymentCommand) error {
	payment, err := cmd.Payment()
	if err != nil {
		return err
	}
	return s.store.ReceivePayment(ctx, payment)
}

func (s *Service) ProcessNext(ctx context.Context) (bool, error) {
	var processed bool
	err := s.store.InTransaction(ctx, func(tx Transaction) error {
		payment, found, err := tx.NextPayment(ctx)
		if err != nil || !found {
			return err
		}
		account, err := tx.LockAccount(ctx, payment.UserID())
		if err != nil && !errors.Is(err, domain.ErrAccountNotFound) {
			return err
		}
		status, err := payment.Charge(account)
		if err != nil {
			return err
		}
		if status == domain.Paid {
			if err := tx.SaveAccount(ctx, account); err != nil {
				return err
			}
		}
		processed = true
		return tx.CompletePayment(ctx, payment.OrderID(), status)
	})
	return processed && err == nil, err
}
