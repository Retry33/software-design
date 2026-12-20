package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"github.com/Retry33/software-design/vyshmarket/internal/contracts"
	"github.com/Retry33/software-design/vyshmarket/internal/payments/application"
	"github.com/Retry33/software-design/vyshmarket/internal/payments/domain"
	"github.com/Retry33/software-design/vyshmarket/internal/platform/outbox"
)

func (s *Store) ReceivePayment(ctx context.Context, p domain.Payment) error {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO inbox (order_id, user_id, amount) VALUES ($1, $2, $3)
		ON CONFLICT (order_id) DO NOTHING`, p.OrderID().Value(), p.UserID().Value(), p.Amount().Value())
	return err
}

func (t transaction) NextPayment(ctx context.Context) (domain.Payment, bool, error) {
	var cmd application.RequestPaymentCommand
	err := t.tx.QueryRow(ctx, `
		SELECT order_id::text, user_id, amount FROM inbox
		WHERE processed_at IS NULL
		ORDER BY received_at, order_id
		LIMIT 1 FOR UPDATE SKIP LOCKED`).Scan(&cmd.OrderID, &cmd.UserID, &cmd.Amount)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Payment{}, false, nil
	}
	if err != nil {
		return domain.Payment{}, false, err
	}
	payment, err := cmd.Payment()
	return payment, err == nil, err
}

func (t transaction) CompletePayment(ctx context.Context, id domain.OrderID, status domain.PaymentStatus) error {
	_, err := t.tx.Exec(ctx, `
		UPDATE inbox SET processed_at = now(), result = $1
		WHERE order_id = $2`, string(status), id.Value())
	if err != nil {
		return err
	}
	event := contracts.PaymentCompleted{OrderID: id.Value(), Success: status == domain.Paid}
	if !event.Success {
		event.Reason = string(status)
	}
	return outbox.Enqueue(ctx, t.tx, id.Value(), event)
}
