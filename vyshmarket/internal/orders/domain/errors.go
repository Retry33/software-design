package domain

import "errors"

var (
	ErrInvalidOrderID     = errors.New("invalid order ID")
	ErrInvalidUserID      = errors.New("invalid user ID")
	ErrInvalidAmount      = errors.New("amount must be positive")
	ErrInvalidDescription = errors.New("description must contain 1 to 500 characters")
	ErrInvalidStatus      = errors.New("invalid order status")
	ErrOrderNotFound      = errors.New("order not found")
)
