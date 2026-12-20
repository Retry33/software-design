package application

import "github.com/Retry33/software-design/vyshmarket/internal/payments/domain"

type TopUpCommand struct {
	UserID string
	Amount int64
}

type RequestPaymentCommand struct {
	OrderID string
	UserID  string
	Amount  int64
}

func (cmd RequestPaymentCommand) Payment() (domain.Payment, error) {
	orderID, err := domain.NewOrderID(cmd.OrderID)
	if err != nil {
		return domain.Payment{}, err
	}
	userID, err := domain.NewUserID(cmd.UserID)
	if err != nil {
		return domain.Payment{}, err
	}
	amount, err := domain.NewMoney(cmd.Amount)
	if err != nil {
		return domain.Payment{}, err
	}
	return domain.NewPayment(orderID, userID, amount)
}
