package remote

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"vyshbuild/internal/web"
)

func TestClientHandlesResponses(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /echo", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Content-Type") != "application/json" {
			t.Error("expected JSON request")
		}
		io.Copy(w, r.Body)
	})
	mux.HandleFunc("GET /conflict", func(w http.ResponseWriter, r *http.Request) {
		web.Fail(w, &web.Problem{Status: 409, Code: "id_conflict", Message: "already registered"})
	})
	mux.HandleFunc("GET /internal", func(w http.ResponseWriter, r *http.Request) {
		web.Fail(w, &web.Problem{Status: 500, Code: "internal", Message: "db connection failed"})
	})
	mux.HandleFunc("GET /bad", func(w http.ResponseWriter, r *http.Request) { io.WriteString(w, "{") })
	mux.HandleFunc("GET /raw", func(w http.ResponseWriter, r *http.Request) { io.WriteString(w, "bytes") })
	mux.HandleFunc("GET /large", func(w http.ResponseWriter, r *http.Request) { w.Write(make([]byte, MaxFile+1)) })
	server := httptest.NewServer(mux)
	defer server.Close()
	c := New("store", server.URL, 3*time.Second)
	ctx := t.Context()
	var out map[string]string
	if err := c.Post(ctx, "/echo", map[string]string{"id": "abc"}, &out); err != nil || out["id"] != "abc" {
		t.Fatalf("json: %v %v", out, err)
	}
	var raw []byte
	if err := c.Do(ctx, "GET", "/raw", nil, &raw); err != nil || string(raw) != "bytes" {
		t.Fatalf("binary: %q, %v", raw, err)
	}
	for _, tc := range []struct {
		path   string
		status int
		code   string
	}{
		{"/conflict", 409, "id_conflict"},
		{"/internal", 503, "store_unavailable"},
		{"/bad", 503, "store_unavailable"},
		{"/unknown", 503, "store_unavailable"},
		{"/large", 503, "store_unavailable"},
	} {
		t.Run(tc.path, func(t *testing.T) {
			var target any = &out
			if tc.path == "/large" {
				target = &raw
			}
			err := c.Do(ctx, "GET", tc.path, nil, target)
			var p *web.Problem
			if !errors.As(err, &p) || p.Status != tc.status || p.Code != tc.code || p.Message == "" {
				t.Fatalf("unexpected problem: %+v", p)
			}
		})
	}
	var unsupported *json.UnsupportedTypeError
	if err := c.Post(ctx, "/echo", make(chan int), &out); !errors.As(err, &unsupported) {
		t.Fatalf("invalid request: %v", err)
	}
	if err := c.Do(ctx, "invalid method", "/bad", nil, &out); err == nil {
		t.Fatal("invalid HTTP method accepted")
	}
}
