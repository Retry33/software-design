package application

import (
	"context"

	"github.com/Retry33/software-design/vyshmarket/internal/orders/domain"
)

type Service struct {
	orders OrderRepository
}

func NewService(orders OrderRepository) *Service {
	return &Service{orders: orders}
}

func (s *Service) Create(ctx context.Context, cmd CreateOrderCommand) (OrderView, error) {
	userID, err := domain.NewUserID(cmd.UserID)
	if err != nil {
		return OrderView{}, err
	}
	amount, err := domain.NewAmount(cmd.Amount)
	if err != nil {
		return OrderView{}, err
	}
	description, err := domain.NewDescription(cmd.Description)
	if err != nil {
		return OrderView{}, err
	}
	order, err := domain.NewOrder(domain.GenerateOrderID(), userID, amount, description)
	if err != nil {
		return OrderView{}, err
	}
	if err := s.orders.CreateWithPayment(ctx, order); err != nil {
		return OrderView{}, err
	}
	return toOrderView(order), nil
}

func (s *Service) List(ctx context.Context, user string) ([]OrderView, error) {
	userID, err := domain.NewUserID(user)
	if err != nil {
		return nil, err
	}
	orders, err := s.orders.ListByUser(ctx, userID)
	if err != nil {
		return nil, err
	}
	views := make([]OrderView, 0, len(orders))
	for _, order := range orders {
		views = append(views, toOrderView(order))
	}
	return views, nil
}

func (s *Service) Status(ctx context.Context, user, id string) (StatusView, error) {
	userID, err := domain.NewUserID(user)
	if err != nil {
		return StatusView{}, err
	}
	orderID, err := domain.NewOrderID(id)
	if err != nil {
		return StatusView{}, err
	}
	order, err := s.orders.FindByUser(ctx, userID, orderID)
	if err != nil {
		return StatusView{}, err
	}
	return StatusView{ID: order.ID().Value(), Status: string(order.Status())}, nil
}

func (s *Service) CompletePayment(ctx context.Context, id string, success bool) error {
	orderID, err := domain.NewOrderID(id)
	if err != nil {
		return err
	}
	return s.orders.Update(ctx, orderID, func(o *domain.Order) bool {
		return o.ApplyPayment(success)
	})
}
