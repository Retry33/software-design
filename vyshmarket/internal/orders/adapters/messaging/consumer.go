package messaging

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/Retry33/software-design/vyshmarket/internal/contracts"
	"github.com/Retry33/software-design/vyshmarket/internal/orders/application"
	"github.com/Retry33/software-design/vyshmarket/internal/orders/domain"
)

type Consumer struct {
	service *application.Service
}

func NewConsumer(service *application.Service) *Consumer {
	return &Consumer{service: service}
}

func (c *Consumer) Handle(ctx context.Context, payload []byte) error {
	var result struct {
		contracts.PaymentCompleted
		Success *bool `json:"success"`
	}
	if err := json.Unmarshal(payload, &result); err != nil {
		return fmt.Errorf("%w: %v", contracts.ErrInvalidMessage, err)
	}
	if result.Success == nil {
		return fmt.Errorf("%w: missing success", contracts.ErrInvalidMessage)
	}
	err := c.service.CompletePayment(ctx, result.OrderID, *result.Success)
	if errors.Is(err, domain.ErrInvalidOrderID) || errors.Is(err, domain.ErrOrderNotFound) {
		return fmt.Errorf("%w: %v", contracts.ErrInvalidMessage, err)
	}
	return err
}
