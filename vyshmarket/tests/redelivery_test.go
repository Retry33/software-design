package tests

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	amqp "github.com/rabbitmq/amqp091-go"

	"github.com/Retry33/software-design/vyshmarket/internal/contracts"
)

type response struct {
	ID      string `json:"id"`
	Status  string `json:"status"`
	Balance int64  `json:"balance"`
}

func TestRedeliveryThroughBroker(t *testing.T) {
	base, broker := os.Getenv("TEST_GATEWAY_URL"), os.Getenv("TEST_AMQP_URL")
	if base == "" || broker == "" {
		t.Skip("set TEST_GATEWAY_URL and TEST_AMQP_URL to run the end-to-end test")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	user := uuid.NewString()
	request := func(method, path, body string, want int) response {
		t.Helper()
		req, err := http.NewRequestWithContext(ctx, method, base+path, strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("X-User-ID", user)
		req.Header.Set("Content-Type", "application/json")
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		if res.StatusCode != want {
			t.Fatalf("%s %s: got %d, want %d", method, path, res.StatusCode, want)
		}
		var result response
		if err := json.NewDecoder(res.Body).Decode(&result); err != nil {
			t.Fatal(err)
		}
		return result
	}
	buy := func() string {
		t.Helper()
		order := request("POST", "/orders", `{"amount":123,"description":"Снежинка"}`, 201)
		if order.Status != "NEW" || order.ID == "" {
			t.Fatalf("unexpected new order: %+v", order)
		}
		for {
			status := request("GET", "/orders/"+order.ID+"/status", "", 200).Status
			if status == "FINISHED" {
				return order.ID
			}
			if status != "NEW" {
				t.Fatalf("unexpected status %q", status)
			}
			time.Sleep(100 * time.Millisecond)
		}
	}

	request("POST", "/accounts", "", 201)
	request("POST", "/accounts/top-up", `{"amount":1000}`, 200)
	id := buy()
	replay(t, ctx, broker, contracts.PaymentRequested{OrderID: id, UserID: user, Amount: 123})
	buy()
	if balance := request("GET", "/accounts/balance", "", 200).Balance; balance != 754 {
		t.Fatalf("two purchases with redelivery: got %d, want 754", balance)
	}
}

func replay(t *testing.T, ctx context.Context, broker string, event contracts.PaymentRequested) {
	t.Helper()
	conn, err := amqp.Dial(broker)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	ch, err := conn.Channel()
	if err != nil {
		t.Fatal(err)
	}
	if err := ch.Confirm(false); err != nil {
		t.Fatal(err)
	}
	payload, err := json.Marshal(event)
	if err != nil {
		t.Fatal(err)
	}
	returned := ch.NotifyReturn(make(chan amqp.Return, 1))
	for _, id := range []string{event.OrderID, uuid.NewString()} {
		confirm, err := ch.PublishWithDeferredConfirmWithContext(ctx, "", contracts.PaymentRequests, true, false, amqp.Publishing{
			MessageId: id, ContentType: "application/json", DeliveryMode: amqp.Persistent, Body: payload,
		})
		if err != nil {
			t.Fatal(err)
		}
		if ok, err := confirm.WaitContext(ctx); !ok || err != nil {
			t.Fatalf("broker did not confirm delivery: %v", err)
		}
		select {
		case r := <-returned:
			t.Fatal(r.ReplyText)
		default:
		}
	}
}
