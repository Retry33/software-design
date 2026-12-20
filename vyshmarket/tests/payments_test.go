package tests

import (
	"fmt"
	"testing"

	"github.com/google/uuid"

	"github.com/Retry33/software-design/vyshmarket/internal/payments/adapters/postgres"
	"github.com/Retry33/software-design/vyshmarket/internal/payments/application"
	"github.com/Retry33/software-design/vyshmarket/internal/platform/outbox"
)

func parallel(t *testing.T, n int, work func(int) error) {
	t.Helper()
	results := make(chan error, n)
	start := make(chan struct{})
	for i := range n {
		go func() {
			<-start
			results <- work(i)
		}()
	}
	close(start)
	for range n {
		if err := <-results; err != nil {
			t.Error(err)
		}
	}
	if t.Failed() {
		t.FailNow()
	}
}

func TestDuplicatePayment(t *testing.T) {
	pool := testDB(t, "payments")
	svc := application.NewService(postgres.New(pool))
	ctx := t.Context()
	if _, err := svc.CreateAccount(ctx, "a"); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.TopUp(ctx, application.TopUpCommand{UserID: "a", Amount: 1000}); err != nil {
		t.Fatal(err)
	}
	cmd := application.RequestPaymentCommand{OrderID: uuid.NewString(), UserID: "a", Amount: 123}
	parallel(t, 20, func(_ int) error {
		if err := svc.AcceptPayment(ctx, cmd); err != nil {
			return err
		}
		_, err := svc.ProcessNext(ctx)
		return err
	})
	view, err := svc.Balance(ctx, "a")
	if err != nil || view.Balance != 877 {
		t.Fatalf("balance %d, err %v", view.Balance, err)
	}
	var received, published int
	err = pool.QueryRow(ctx, `
        SELECT (SELECT count(*) FROM inbox WHERE result='paid'),
               (SELECT count(*) FROM outbox WHERE payload->>'success'='true')`).Scan(&received, &published)
	if err != nil || received != 1 || published != 1 {
		t.Fatalf("inbox %d, outbox %d, err %v", received, published, err)
	}
}

func TestConcurrentBalanceChanges(t *testing.T) {
	pool := testDB(t, "payments")
	svc := application.NewService(postgres.New(pool))
	ctx := t.Context()
	if _, err := svc.CreateAccount(ctx, "a"); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.TopUp(ctx, application.TopUpCommand{UserID: "a", Amount: 1000}); err != nil {
		t.Fatal(err)
	}
	const orders = 20
	for range orders {
		if err := svc.AcceptPayment(ctx, application.RequestPaymentCommand{OrderID: uuid.NewString(), UserID: "a", Amount: 50}); err != nil {
			t.Fatal(err)
		}
	}
	parallel(t, 2*orders, func(i int) error {
		if i%2 == 0 {
			_, err := svc.TopUp(ctx, application.TopUpCommand{UserID: "a", Amount: 17})
			return err
		}
		ok, err := svc.ProcessNext(ctx)
		if err == nil && !ok {
			return fmt.Errorf("no payment processed by worker %d", i)
		}
		return err
	})
	view, err := svc.Balance(ctx, "a")
	if err != nil || view.Balance != 340 {
		t.Fatalf("balance %d, want 340, err %v", view.Balance, err)
	}
}

func TestRejectedPaymentIsFinal(t *testing.T) {
	for _, reason := range []string{"account_not_found", "insufficient_funds"} {
		t.Run(reason, func(t *testing.T) {
			pool := testDB(t, "payments")
			svc := application.NewService(postgres.New(pool))
			ctx := t.Context()
			create := func() {
				if _, err := svc.CreateAccount(ctx, "a"); err != nil {
					t.Fatal(err)
				}
			}
			if reason == "insufficient_funds" {
				create()
			}
			cmd := application.RequestPaymentCommand{OrderID: uuid.NewString(), UserID: "a", Amount: 123}
			if err := svc.AcceptPayment(ctx, cmd); err != nil {
				t.Fatal(err)
			}
			if ok, err := svc.ProcessNext(ctx); !ok || err != nil {
				t.Fatalf("processed %t, err %v", ok, err)
			}
			if reason == "account_not_found" {
				create()
			}
			if _, err := svc.TopUp(ctx, application.TopUpCommand{UserID: "a", Amount: 1000}); err != nil {
				t.Fatal(err)
			}
			if err := svc.AcceptPayment(ctx, cmd); err != nil {
				t.Fatal(err)
			}
			if ok, err := svc.ProcessNext(ctx); ok || err != nil {
				t.Fatalf("replayed refusal: processed %t, err %v", ok, err)
			}
			var got string
			if err := pool.QueryRow(ctx, "SELECT payload->>'reason' FROM outbox").Scan(&got); err != nil || got != reason {
				t.Fatalf("reason %q, err %v", got, err)
			}
			view, err := svc.Balance(ctx, "a")
			if err != nil || view.Balance != 1000 {
				t.Fatalf("balance %d, err %v", view.Balance, err)
			}
		})
	}
}

func TestFailedOutboxInsertRollsBackPayment(t *testing.T) {
	pool := testDB(t, "payments")
	svc := application.NewService(postgres.New(pool))
	ctx := t.Context()
	if _, err := svc.CreateAccount(ctx, "a"); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.TopUp(ctx, application.TopUpCommand{UserID: "a", Amount: 100}); err != nil {
		t.Fatal(err)
	}
	cmd := application.RequestPaymentCommand{OrderID: uuid.NewString(), UserID: "a", Amount: 25}
	if err := svc.AcceptPayment(ctx, cmd); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO outbox(order_id,payload) VALUES ($1,'{}')`, cmd.OrderID); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.ProcessNext(ctx); err == nil {
		t.Fatal("expected failure on duplicate outbox key")
	}
	view, err := svc.Balance(ctx, "a")
	if err != nil || view.Balance != 100 {
		t.Fatalf("failed transaction changed balance: %v %v", view, err)
	}
	if _, err := pool.Exec(ctx, "DELETE FROM outbox WHERE order_id=$1", cmd.OrderID); err != nil {
		t.Fatal(err)
	}
	if ok, err := svc.ProcessNext(ctx); !ok || err != nil {
		t.Fatalf("retry failed: processed %t, error %v", ok, err)
	}
	view, err = svc.Balance(ctx, "a")
	if err != nil || view.Balance != 75 {
		t.Fatalf("balance after retry: %v %v", view, err)
	}
	store := outbox.NewStore(pool)
	msg, err := store.Next(ctx)
	if err != nil || msg.ID != cmd.OrderID {
		t.Fatalf("missing result: %v, %v", msg, err)
	}
	if err := store.MarkPublished(ctx, msg.ID); err != nil {
		t.Fatal(err)
	}
	if msg, err := store.Next(ctx); err != nil || msg.ID != "" {
		t.Fatalf("published result still pending: %v, %v", msg, err)
	}
}
