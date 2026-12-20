package postgres

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Retry33/software-design/vyshmarket/internal/contracts"
	"github.com/Retry33/software-design/vyshmarket/internal/orders/domain"
	"github.com/Retry33/software-design/vyshmarket/internal/platform/outbox"
)

type Store struct {
	pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) *Store {
	return &Store{pool: pool}
}

func (s *Store) CreateWithPayment(ctx context.Context, o *domain.Order) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `
			INSERT INTO orders (id, user_id, amount, description, status)
			VALUES ($1, $2, $3, $4, $5)`,
			o.ID().Value(), o.UserID().Value(), o.Amount().Value(), o.Description().Value(), string(o.Status()))
		if err != nil {
			return err
		}

		event := contracts.PaymentRequested{
			OrderID: o.ID().Value(),
			UserID:  o.UserID().Value(),
			Amount:  o.Amount().Value(),
		}
		return outbox.Enqueue(ctx, tx, event.OrderID, event)
	})
}

func (s *Store) FindByUser(ctx context.Context, userID domain.UserID, id domain.OrderID) (*domain.Order, error) {
	return scanOrder(s.pool.QueryRow(ctx, `
		SELECT id::text, user_id, amount, description, status
		FROM orders WHERE user_id = $1 AND id = $2`, userID.Value(), id.Value()))
}

func (s *Store) ListByUser(ctx context.Context, userID domain.UserID) ([]*domain.Order, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id::text, user_id, amount, description, status
		FROM orders WHERE user_id = $1
		ORDER BY created_at DESC, id DESC`, userID.Value())
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var orders []*domain.Order
	for rows.Next() {
		order, err := scanOrder(rows)
		if err != nil {
			return nil, err
		}
		orders = append(orders, order)
	}
	return orders, rows.Err()
}

func (s *Store) Update(ctx context.Context, id domain.OrderID, apply func(*domain.Order) bool) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		order, err := scanOrder(tx.QueryRow(ctx, `
			SELECT id::text, user_id, amount, description, status
			FROM orders WHERE id = $1 FOR UPDATE`, id.Value()))
		if err != nil {
			return err
		}
		if !apply(order) {
			return nil
		}
		_, err = tx.Exec(ctx, "UPDATE orders SET status = $1 WHERE id = $2", string(order.Status()), id.Value())
		return err
	})
}
