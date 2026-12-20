package domain

type Payment struct {
	orderID OrderID
	userID  UserID
	amount  Money
}

func NewPayment(orderID OrderID, userID UserID, amount Money) (Payment, error) {
	if orderID.Value() == "" {
		return Payment{}, ErrInvalidOrderID
	}
	if userID.Value() == "" {
		return Payment{}, ErrInvalidUserID
	}
	if amount.Value() <= 0 {
		return Payment{}, ErrInvalidAmount
	}
	return Payment{orderID: orderID, userID: userID, amount: amount}, nil
}

func (p Payment) OrderID() OrderID {
	return p.orderID
}

func (p Payment) UserID() UserID {
	return p.userID
}

func (p Payment) Amount() Money {
	return p.amount
}

func (p Payment) Charge(account *Account) (PaymentStatus, error) {
	if p.orderID.Value() == "" {
		return "", ErrInvalidOrderID
	}
	if account == nil {
		return AccountMissing, nil
	}
	if p.userID != account.UserID() {
		return "", ErrAccountMismatch
	}
	if !account.debit(p.amount) {
		return InsufficientFunds, nil
	}
	return Paid, nil
}
