package domain

type PaymentStatus string

const (
	Paid              PaymentStatus = "paid"
	AccountMissing    PaymentStatus = "account_not_found"
	InsufficientFunds PaymentStatus = "insufficient_funds"
)
