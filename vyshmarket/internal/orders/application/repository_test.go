package application_test

import (
	"context"

	"github.com/Retry33/software-design/vyshmarket/internal/orders/domain"
)

type fakeOrders struct {
	orders map[domain.OrderID]*domain.Order
	writes int
	err    error
}

func (f *fakeOrders) CreateWithPayment(_ context.Context, o *domain.Order) error {
	if f.err != nil {
		return f.err
	}
	f.orders[o.ID()] = o
	return nil
}

func (f *fakeOrders) ListByUser(_ context.Context, user domain.UserID) ([]*domain.Order, error) {
	if f.err != nil {
		return nil, f.err
	}
	var orders []*domain.Order
	for _, o := range f.orders {
		if o.UserID() == user {
			orders = append(orders, o)
		}
	}
	return orders, nil
}

func (f *fakeOrders) FindByUser(_ context.Context, user domain.UserID, id domain.OrderID) (*domain.Order, error) {
	order, ok := f.orders[id]
	if !ok || order.UserID() != user {
		return nil, domain.ErrOrderNotFound
	}
	return order, nil
}

func (f *fakeOrders) Update(_ context.Context, id domain.OrderID, apply func(*domain.Order) bool) error {
	order, ok := f.orders[id]
	if !ok {
		return domain.ErrOrderNotFound
	}
	if apply(order) {
		f.writes++
	}
	return nil
}
