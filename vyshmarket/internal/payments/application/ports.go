package application

import (
	"context"

	"github.com/Retry33/software-design/vyshmarket/internal/payments/domain"
)

type Store interface {
	CreateAccount(context.Context, *domain.Account) error
	AccountByUser(context.Context, domain.UserID) (*domain.Account, error)
	ReceivePayment(context.Context, domain.Payment) error
	InTransaction(context.Context, func(Transaction) error) error
}

type Transaction interface {
	LockAccount(context.Context, domain.UserID) (*domain.Account, error)
	SaveAccount(context.Context, *domain.Account) error
	NextPayment(context.Context) (domain.Payment, bool, error)
	CompletePayment(context.Context, domain.OrderID, domain.PaymentStatus) error
}
