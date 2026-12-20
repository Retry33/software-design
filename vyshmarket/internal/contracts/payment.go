package contracts

import "errors"

var ErrInvalidMessage = errors.New("invalid message")

const (
	PaymentRequests = "payment.requested"
	PaymentResults  = "payment.completed"
)

type PaymentRequested struct {
	OrderID string `json:"order_id"`
	UserID  string `json:"user_id"`
	Amount  int64  `json:"amount"`
}

type PaymentCompleted struct {
	OrderID string `json:"order_id"`
	Success bool   `json:"success"`
	Reason  string `json:"reason,omitempty"`
}
