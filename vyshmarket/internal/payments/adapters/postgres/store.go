package postgres

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Retry33/software-design/vyshmarket/internal/payments/application"
)

type Store struct {
	pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) *Store {
	return &Store{pool: pool}
}

type transaction struct {
	tx pgx.Tx
}

func (s *Store) InTransaction(ctx context.Context, fn func(application.Transaction) error) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		return fn(transaction{tx: tx})
	})
}
