package application

import "github.com/Retry33/software-design/vyshmarket/internal/orders/domain"

type OrderView struct {
	ID          string `json:"id"`
	UserID      string `json:"user_id"`
	Amount      int64  `json:"amount"`
	Description string `json:"description"`
	Status      string `json:"status"`
}

type StatusView struct {
	ID     string `json:"id"`
	Status string `json:"status"`
}

func toOrderView(o *domain.Order) OrderView {
	return OrderView{
		ID:          o.ID().Value(),
		UserID:      o.UserID().Value(),
		Amount:      o.Amount().Value(),
		Description: o.Description().Value(),
		Status:      string(o.Status()),
	}
}
