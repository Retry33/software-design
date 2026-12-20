package httpapi_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Retry33/software-design/vyshmarket/internal/payments/adapters/http"
	"github.com/Retry33/software-design/vyshmarket/internal/payments/application"
	"github.com/Retry33/software-design/vyshmarket/internal/payments/domain"
)

type fakeAccounts struct {
	application.Store
	application.Transaction
	account *domain.Account
	err     error
}

func (s *fakeAccounts) CreateAccount(_ context.Context, account *domain.Account) error {
	if s.account != nil {
		return domain.ErrAccountExists
	}
	s.account = account
	return nil
}

func (s *fakeAccounts) AccountByUser(_ context.Context, id domain.UserID) (*domain.Account, error) {
	if s.err != nil {
		return nil, s.err
	}
	if s.account == nil || s.account.UserID() != id {
		return nil, domain.ErrAccountNotFound
	}
	return s.account, nil
}

func (s *fakeAccounts) InTransaction(_ context.Context, fn func(application.Transaction) error) error {
	return fn(s)
}

func (s *fakeAccounts) LockAccount(ctx context.Context, id domain.UserID) (*domain.Account, error) {
	return s.AccountByUser(ctx, id)
}

func (s *fakeAccounts) SaveAccount(_ context.Context, account *domain.Account) error {
	s.account = account
	return nil
}

func request(handler http.Handler, method, path, user, body string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	if user != "" {
		r.Header.Set("X-User-ID", user)
	}
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, r)
	return w
}

func TestAccountEndpoints(t *testing.T) {
	handler := httpapi.NewHandler(application.NewService(&fakeAccounts{}))
	steps := []struct {
		method, path, body string
		wantStatus         int
		wantBalance        int64
	}{
		{"POST", "/accounts", "", 201, 0},
		{"POST", "/accounts/top-up", `{"amount":175}`, 200, 175},
		{"GET", "/accounts/balance", "", 200, 175},
	}
	for _, step := range steps {
		w := request(handler, step.method, step.path, "user-1", step.body)
		if w.Code != step.wantStatus || !strings.HasPrefix(w.Header().Get("Content-Type"), "application/json") {
			t.Fatalf("%s: %d, %s", step.path, w.Code, w.Body)
		}
		var response struct {
			UserID  string `json:"user_id"`
			Balance *int64 `json:"balance"`
		}
		if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
			t.Fatal(err)
		}
		if response.UserID != "user-1" || response.Balance == nil || *response.Balance != step.wantBalance {
			t.Fatalf("%s: %s", step.path, w.Body)
		}
	}
}

func TestAccountErrors(t *testing.T) {
	handler := httpapi.NewHandler(application.NewService(&fakeAccounts{}))
	if w := request(handler, "POST", "/accounts", "user-1", ""); w.Code != 201 {
		t.Fatalf("setup: %d, %s", w.Code, w.Body)
	}
	tests := []struct {
		name, method, path, user, body string
		wantStatus                     int
	}{
		{"missing header", "POST", "/accounts", "", "", 400},
		{"unexpected fields", "POST", "/accounts", "other", `{"balance":10}`, 400},
		{"duplicate", "POST", "/accounts", "user-1", "", 409},
		{"no account", "GET", "/accounts/balance", "other", "", 404},
		{"missing top-up account", "POST", "/accounts/top-up", "other", `{"amount":1}`, 404},
		{"zero amount", "POST", "/accounts/top-up", "user-1", `{"amount":0}`, 400},
		{"fractional kopecks", "POST", "/accounts/top-up", "user-1", `{"amount":1.5}`, 400},
		{"invalid JSON", "POST", "/accounts/top-up", "user-1", "{", 400},
		{"extra JSON", "POST", "/accounts/top-up", "user-1", `{"amount":1} {}`, 400},
		{"forged user", "POST", "/accounts/top-up", "user-1", `{"amount":1,"user_id":"other"}`, 400},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := request(handler, tt.method, tt.path, tt.user, tt.body)
			var body map[string]string
			if w.Code != tt.wantStatus || json.Unmarshal(w.Body.Bytes(), &body) != nil || body["error"] == "" {
				t.Fatalf("response: %d %s", w.Code, w.Body)
			}
		})
	}
}

func TestInternalErrorHidesDetails(t *testing.T) {
	store := &fakeAccounts{err: errors.New("private database details")}
	handler := httpapi.NewHandler(application.NewService(store))
	w := request(handler, "GET", "/accounts/balance", "user-1", "")
	if w.Code != 500 || strings.Contains(w.Body.String(), "private") {
		t.Fatalf("response: %d %s", w.Code, w.Body)
	}
}
