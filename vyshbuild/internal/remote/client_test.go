package remote

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"vyshbuild/internal/web"
)

func TestDeadline(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { <-r.Context().Done() }))
	defer server.Close()
	client := New("analysis", server.URL, 50*time.Millisecond)
	err := client.Do(context.Background(), "GET", "/", nil, nil)
	var p *web.Problem
	if !errors.As(err, &p) || p.Status != 504 || p.Code != "analysis_timeout" {
		t.Fatal(err)
	}
}
