package application

import (
	"context"

	"github.com/Retry33/software-design/vyshmarket/internal/orders/domain"
)

type OrderRepository interface {
	CreateWithPayment(ctx context.Context, order *domain.Order) error
	ListByUser(ctx context.Context, userID domain.UserID) ([]*domain.Order, error)
	FindByUser(ctx context.Context, userID domain.UserID, id domain.OrderID) (*domain.Order, error)
	Update(ctx context.Context, id domain.OrderID, apply func(*domain.Order) bool) error
}
