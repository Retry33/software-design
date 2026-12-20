package domain

import "math"

type Account struct {
	userID  UserID
	balance int64
}

func NewAccount(userID UserID) (*Account, error) {
	return RestoreAccount(userID, 0)
}

func RestoreAccount(userID UserID, balance int64) (*Account, error) {
	if userID.Value() == "" {
		return nil, ErrInvalidUserID
	}
	if balance < 0 {
		return nil, ErrInvalidBalance
	}
	return &Account{userID: userID, balance: balance}, nil
}

func (a *Account) UserID() UserID {
	return a.userID
}

func (a *Account) Balance() int64 {
	return a.balance
}

func (a *Account) TopUp(amount Money) error {
	if a.userID.Value() == "" {
		return ErrInvalidUserID
	}
	if amount.Value() <= 0 {
		return ErrInvalidAmount
	}
	if amount.Value() > math.MaxInt64-a.balance {
		return ErrBalanceOverflow
	}
	a.balance += amount.Value()
	return nil
}

func (a *Account) debit(amount Money) bool {
	if amount.Value() > a.balance {
		return false
	}
	a.balance -= amount.Value()
	return true
}
