package httpapi_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	httpapi "github.com/Retry33/software-design/vyshmarket/internal/orders/adapters/http"
	"github.com/Retry33/software-design/vyshmarket/internal/orders/application"
	"github.com/Retry33/software-design/vyshmarket/internal/orders/domain"
)

type fakeOrders struct {
	application.OrderRepository
	order *domain.Order
	err   error
}

func (f *fakeOrders) CreateWithPayment(_ context.Context, o *domain.Order) error {
	if f.err != nil {
		return f.err
	}
	f.order = o
	return nil
}

func (f *fakeOrders) ListByUser(_ context.Context, user domain.UserID) ([]*domain.Order, error) {
	if f.err != nil {
		return nil, f.err
	}
	if f.order != nil && f.order.UserID() == user {
		return []*domain.Order{f.order}, nil
	}
	return nil, nil
}

func (f *fakeOrders) FindByUser(_ context.Context, user domain.UserID, id domain.OrderID) (*domain.Order, error) {
	if f.order == nil || f.order.UserID() != user || f.order.ID() != id {
		return nil, domain.ErrOrderNotFound
	}
	return f.order, nil
}

func request(h http.Handler, method, path, user, body string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	if user != "" {
		r.Header.Set("X-User-ID", user)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

func TestOrdersHTTP(t *testing.T) {
	repo := &fakeOrders{}
	h := httpapi.NewHandler(application.NewService(repo))
	w := request(h, "POST", "/orders", "alice", `{"amount":2800,"description":"Кофе"}`)
	if w.Code != http.StatusCreated || repo.order == nil {
		t.Fatalf("create: %d %s", w.Code, w.Body)
	}
	var created application.OrderView
	if err := json.Unmarshal(w.Body.Bytes(), &created); err != nil {
		t.Fatal(err)
	}
	want := application.OrderView{ID: repo.order.ID().Value(), UserID: "alice", Amount: 2800, Description: "Кофе", Status: "NEW"}
	if created != want {
		t.Fatalf("create: got %+v, want %+v", created, want)
	}

	w = request(h, "GET", "/orders", "alice", "")
	var list []application.OrderView
	if err := json.Unmarshal(w.Body.Bytes(), &list); err != nil {
		t.Fatal(err)
	}
	if w.Code != http.StatusOK || len(list) != 1 || list[0] != want {
		t.Fatalf("list: %d %s", w.Code, w.Body)
	}
	w = request(h, "GET", "/orders", "bob", "")
	if w.Code != http.StatusOK || strings.TrimSpace(w.Body.String()) != "[]" {
		t.Fatalf("empty list: %d %s", w.Code, w.Body)
	}

	repo.order.ApplyPayment(true)
	path := "/orders/" + created.ID + "/status"
	w = request(h, "GET", path, "alice", "")
	var status application.StatusView
	if err := json.Unmarshal(w.Body.Bytes(), &status); err != nil {
		t.Fatal(err)
	}
	if w.Code != http.StatusOK || status.ID != created.ID || status.Status != "FINISHED" {
		t.Fatalf("status: %d %s", w.Code, w.Body)
	}
	if w := request(h, "GET", path, "bob", ""); w.Code != http.StatusNotFound {
		t.Fatalf("other user: %d %s", w.Code, w.Body)
	}
}

func TestInvalidRequests(t *testing.T) {
	repo := &fakeOrders{}
	h := httpapi.NewHandler(application.NewService(repo))
	for _, tt := range []struct {
		name, method, path, user, body string
	}{
		{"malformed JSON", "POST", "/orders", "alice", "{"},
		{"trailing JSON", "POST", "/orders", "alice", `{"amount":1,"description":"a"} {}`},
		{"fractional kopecks", "POST", "/orders", "alice", `{"amount":1.1,"description":"a"}`},
		{"overridden user", "POST", "/orders", "alice", `{"amount":1,"description":"a","user_id":"bob"}`},
		{"nonpositive amount", "POST", "/orders", "alice", `{"amount":0,"description":"a"}`},
		{"missing description", "POST", "/orders", "alice", `{"amount":1}`},
		{"missing user", "POST", "/orders", "", `{"amount":1,"description":"a"}`},
		{"missing list user", "GET", "/orders", "", ""},
		{"invalid order ID", "GET", "/orders/bad/status", "alice", ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			w := request(h, tt.method, tt.path, tt.user, tt.body)
			var body map[string]string
			if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
				t.Fatal(err)
			}
			if w.Code != http.StatusBadRequest || body["error"] == "" || repo.order != nil {
				t.Fatalf("got %d %s, stored order: %v", w.Code, w.Body, repo.order)
			}
		})
	}
}

func TestStorageErrorIsPrivate(t *testing.T) {
	repo := &fakeOrders{err: errors.New("database connection details")}
	h := httpapi.NewHandler(application.NewService(repo))
	for _, method := range []string{"GET", "POST"} {
		w := request(h, method, "/orders", "alice", `{"amount":1,"description":"a"}`)
		if w.Code != http.StatusInternalServerError || strings.Contains(w.Body.String(), repo.err.Error()) {
			t.Fatalf("%s: %d %s", method, w.Code, w.Body)
		}
	}
}
