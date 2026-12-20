package postgres

import (
	"errors"

	"github.com/jackc/pgx/v5"

	"github.com/Retry33/software-design/vyshmarket/internal/orders/domain"
)

func scanOrder(row pgx.Row) (*domain.Order, error) {
	var rawID, rawUser, rawDescription, status string
	var rawAmount int64
	err := row.Scan(&rawID, &rawUser, &rawAmount, &rawDescription, &status)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrOrderNotFound
	}
	if err != nil {
		return nil, err
	}

	id, err := domain.NewOrderID(rawID)
	if err != nil {
		return nil, err
	}
	userID, err := domain.NewUserID(rawUser)
	if err != nil {
		return nil, err
	}
	amount, err := domain.NewAmount(rawAmount)
	if err != nil {
		return nil, err
	}
	description, err := domain.NewDescription(rawDescription)
	if err != nil {
		return nil, err
	}
	return domain.RestoreOrder(id, userID, amount, description, domain.Status(status))
}
