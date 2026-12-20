package application

import "github.com/Retry33/software-design/vyshmarket/internal/payments/domain"

type AccountView struct {
	UserID  string `json:"user_id"`
	Balance int64  `json:"balance"`
}

func toAccountView(account *domain.Account) AccountView {
	return AccountView{UserID: account.UserID().Value(), Balance: account.Balance()}
}
