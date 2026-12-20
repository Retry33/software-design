package outbox

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func Enqueue(ctx context.Context, tx pgx.Tx, orderID string, event any) error {
	payload, err := json.Marshal(event)
	if err != nil {
		return err
	}

	_, err = tx.Exec(ctx, "INSERT INTO outbox (order_id, payload) VALUES ($1, $2)", orderID, payload)
	return err
}

type Store struct {
	pool *pgxpool.Pool
}

func NewStore(pool *pgxpool.Pool) *Store {
	return &Store{pool: pool}
}

func (s *Store) Next(ctx context.Context) (Message, error) {
	var msg Message
	err := s.pool.QueryRow(ctx, `
        SELECT order_id::text, payload
        FROM outbox
        WHERE published_at IS NULL
        ORDER BY created_at, order_id LIMIT 1`).Scan(&msg.ID, &msg.Payload)
	if errors.Is(err, pgx.ErrNoRows) {
		return Message{}, nil
	}
	return msg, err
}

func (s *Store) MarkPublished(ctx context.Context, id string) error {
	_, err := s.pool.Exec(ctx, `
        UPDATE outbox SET published_at = now()
        WHERE order_id = $1 AND published_at IS NULL`, id)
	return err
}
