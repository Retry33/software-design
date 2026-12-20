package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"github.com/Retry33/software-design/vyshmarket/internal/payments/domain"
)

func (s *Store) CreateAccount(ctx context.Context, account *domain.Account) error {
	tag, err := s.pool.Exec(ctx, `
		INSERT INTO accounts (user_id, balance) VALUES ($1, $2)
		ON CONFLICT (user_id) DO NOTHING`, account.UserID().Value(), account.Balance())
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrAccountExists
	}
	return nil
}

func (s *Store) AccountByUser(ctx context.Context, id domain.UserID) (*domain.Account, error) {
	row := s.pool.QueryRow(ctx, "SELECT balance FROM accounts WHERE user_id = $1", id.Value())
	return scanAccount(row, id)
}

func (t transaction) LockAccount(ctx context.Context, id domain.UserID) (*domain.Account, error) {
	row := t.tx.QueryRow(ctx, "SELECT balance FROM accounts WHERE user_id = $1 FOR UPDATE", id.Value())
	return scanAccount(row, id)
}

func scanAccount(row pgx.Row, id domain.UserID) (*domain.Account, error) {
	var balance int64
	if err := row.Scan(&balance); errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrAccountNotFound
	} else if err != nil {
		return nil, err
	}
	return domain.RestoreAccount(id, balance)
}

func (t transaction) SaveAccount(ctx context.Context, account *domain.Account) error {
	_, err := t.tx.Exec(ctx, "UPDATE accounts SET balance = $1 WHERE user_id = $2",
		account.Balance(), account.UserID().Value())
	return err
}
