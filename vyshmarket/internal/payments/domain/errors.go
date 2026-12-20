package domain

import "errors"

var (
	ErrInvalidOrderID  = errors.New("invalid order ID")
	ErrInvalidUserID   = errors.New("invalid user ID")
	ErrInvalidAmount   = errors.New("amount must be positive")
	ErrInvalidBalance  = errors.New("balance cannot be negative")
	ErrBalanceOverflow = errors.New("balance would overflow")
	ErrAccountExists   = errors.New("account already exists")
	ErrAccountNotFound = errors.New("account not found")
	ErrAccountMismatch = errors.New("payment belongs to a different user")
)
