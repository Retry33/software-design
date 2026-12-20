package messaging

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/Retry33/software-design/vyshmarket/internal/contracts"
	"github.com/Retry33/software-design/vyshmarket/internal/payments/application"
	"github.com/Retry33/software-design/vyshmarket/internal/payments/domain"
)

type Consumer struct {
	service *application.Service
}

func NewConsumer(service *application.Service) *Consumer {
	return &Consumer{service: service}
}

func (c *Consumer) Handle(ctx context.Context, payload []byte) error {
	var event contracts.PaymentRequested
	if err := json.Unmarshal(payload, &event); err != nil {
		return fmt.Errorf("%w: %v", contracts.ErrInvalidMessage, err)
	}
	err := c.service.AcceptPayment(ctx, application.RequestPaymentCommand{
		OrderID: event.OrderID,
		UserID:  event.UserID,
		Amount:  event.Amount,
	})
	if errors.Is(err, domain.ErrInvalidOrderID) || errors.Is(err, domain.ErrInvalidUserID) || errors.Is(err, domain.ErrInvalidAmount) {
		return fmt.Errorf("%w: %v", contracts.ErrInvalidMessage, err)
	}
	return err
}
