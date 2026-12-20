package tests

import (
	"encoding/json"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/Retry33/software-design/vyshmarket/internal/contracts"
	"github.com/Retry33/software-design/vyshmarket/internal/orders/adapters/postgres"
	"github.com/Retry33/software-design/vyshmarket/internal/orders/application"
	"github.com/Retry33/software-design/vyshmarket/internal/orders/domain"
)

func TestOrdersSavePaymentRequestAndProtectFinalStatus(t *testing.T) {
	ctx := t.Context()
	pool := testDB(t, "orders")
	service := application.NewService(postgres.New(pool))
	alice, err := service.Create(ctx, application.CreateOrderCommand{UserID: "alice", Amount: 3400, Description: "Кофе"})
	if err != nil {
		t.Fatal(err)
	}
	bob, err := service.Create(ctx, application.CreateOrderCommand{UserID: "bob", Amount: 2500, Description: "Чай"})
	if err != nil {
		t.Fatal(err)
	}

	var payload []byte
	err = pool.QueryRow(ctx, `
		SELECT payload FROM outbox
		WHERE order_id = $1 AND published_at IS NULL`, alice.ID).Scan(&payload)
	if err != nil {
		t.Fatal(err)
	}
	var event contracts.PaymentRequested
	if err := json.Unmarshal(payload, &event); err != nil {
		t.Fatal(err)
	}
	want := contracts.PaymentRequested{OrderID: alice.ID, UserID: alice.UserID, Amount: alice.Amount}
	if event != want {
		t.Fatalf("outbox payload: got %+v, want %+v", event, want)
	}

	for _, result := range []bool{true, true, false} {
		if err := service.CompletePayment(ctx, alice.ID, result); err != nil {
			t.Fatal(err)
		}
	}
	if err := service.CompletePayment(ctx, bob.ID, false); err != nil {
		t.Fatal(err)
	}
	alice.Status = "FINISHED"
	orders, err := service.List(ctx, "alice")
	if err != nil || len(orders) != 1 || orders[0] != alice {
		t.Fatalf("orders for alice: got %+v, %v, want [%+v]", orders, err, alice)
	}
	status, err := service.Status(ctx, "bob", bob.ID)
	if err != nil || status.Status != "CANCELLED" {
		t.Fatalf("status for bob: got %+v, %v, want CANCELLED", status, err)
	}
	if _, err := service.Status(ctx, "alice", bob.ID); !errors.Is(err, domain.ErrOrderNotFound) {
		t.Fatalf("status of another user's order: %v", err)
	}
}

func TestOrdersRollbackOnOutboxConflict(t *testing.T) {
	ctx := t.Context()
	pool := testDB(t, "orders")
	store := postgres.New(pool)
	id := domain.GenerateOrderID()
	user, err := domain.NewUserID("alice")
	if err != nil {
		t.Fatal(err)
	}
	amount, err := domain.NewAmount(100)
	if err != nil {
		t.Fatal(err)
	}
	description, err := domain.NewDescription("Стикер")
	if err != nil {
		t.Fatal(err)
	}
	order, err := domain.NewOrder(id, user, amount, description)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := pool.Exec(ctx, "INSERT INTO outbox (order_id, payload) VALUES ($1, '{}')", id.Value()); err != nil {
		t.Fatal(err)
	}
	err = store.CreateWithPayment(ctx, order)
	var conflict *pgconn.PgError
	if !errors.As(err, &conflict) || conflict.Code != "23505" {
		t.Fatalf("expected outbox unique violation, got %v", err)
	}
	if _, err := store.FindByUser(ctx, user, id); !errors.Is(err, domain.ErrOrderNotFound) {
		t.Fatalf("expected rollback of order insert, got %v", err)
	}
}
