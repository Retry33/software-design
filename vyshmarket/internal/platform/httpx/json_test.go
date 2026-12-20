package httpx_test

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Retry33/software-design/vyshmarket/internal/platform/httpx"
)

func TestDecode(t *testing.T) {
	tests := []struct {
		body  string
		valid bool
	}{
		{`{"amount":1}`, true},
		{`{"amount":1,"extra":2}`, false},
		{`{"amount":1}{"amount":2}`, false},
		{`{"amount":1}!`, false},
		{`{"amount":1.5}`, false},
		{`{"amount":1}` + strings.Repeat(" ", 65536), false},
	}
	for i, tc := range tests {
		req := httptest.NewRequest("POST", "/", strings.NewReader(tc.body))
		var body struct {
			Amount int64 `json:"amount"`
		}
		err := httpx.Decode(httptest.NewRecorder(), req, &body)
		if (err == nil) != tc.valid {
			t.Errorf("case %d: error %v, want valid %t", i, err, tc.valid)
		}
	}
}

func TestUserIDRequiresSingleHeader(t *testing.T) {
	req := httptest.NewRequest("GET", "/", nil)
	req.Header.Add("X-User-ID", " u1 ")
	if id := httpx.UserID(req); id != "u1" {
		t.Fatalf("got %q", id)
	}
	req.Header.Add("X-User-ID", "u2")
	if id := httpx.UserID(req); id != "" {
		t.Fatalf("ambiguous user %q", id)
	}
}

func TestError(t *testing.T) {
	w := httptest.NewRecorder()
	httpx.Error(w, 400, "bad request")
	if w.Code != 400 || strings.TrimSpace(w.Body.String()) != `{"error":"bad request"}` || !strings.HasPrefix(w.Header().Get("Content-Type"), "application/json") {
		t.Fatalf("unexpected response: %v", w)
	}
}
