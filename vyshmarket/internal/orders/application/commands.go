package application

type CreateOrderCommand struct {
	UserID      string
	Amount      int64
	Description string
}
