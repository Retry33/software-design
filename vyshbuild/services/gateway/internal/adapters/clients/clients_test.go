package clients

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"vyshbuild/internal/remote"
	"vyshbuild/services/gateway/internal/application"
)

func TestServiceContracts(t *testing.T) {
	sub := application.Submission{ID: "abc", Assignment: "hw", Artifact: "sha", Student: "alice"}
	report := application.Report{ID: "abc", Status: "PASSED", Success: true}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /artifacts", func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil || string(body) != "zip" || r.Header.Get("Content-Type") != "application/octet-stream" {
			t.Error("wrong artifact payload")
		}
		io.WriteString(w, `{"id":"sha"}`)
	})
	respond := func(value any) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			if r.Method == "POST" {
				var got application.Submission
				if err := json.NewDecoder(r.Body).Decode(&got); err != nil || got != sub || r.Header.Get("Content-Type") != "application/json" {
					t.Errorf("%s: got %+v, error %v", r.URL, got, err)
				}
			}
			json.NewEncoder(w).Encode(value)
		}
	}
	mux.HandleFunc("POST /submissions", respond(sub))
	mux.HandleFunc("GET /submissions/abc", respond(sub))
	mux.HandleFunc("GET /assignments/hw/submissions", respond([]application.Submission{sub}))
	mux.HandleFunc("POST /reports", respond(report))
	mux.HandleFunc("GET /reports/abc", respond(report))
	mux.HandleFunc("GET /assignments/hw/reports", respond([]application.Report{report}))
	server := httptest.NewServer(mux)
	defer server.Close()
	c := remote.New("test", server.URL, 2*time.Second)
	registry := Registry{Client: c}
	analysis := Analysis{Client: c}
	ctx := t.Context()
	if hash, err := (Store{Client: c}).Save(ctx, []byte("zip")); err != nil || hash != "sha" {
		t.Fatalf("save: %q, %v", hash, err)
	}
	if got, err := registry.Register(ctx, sub); err != nil || got != sub {
		t.Fatalf("register: %+v, %v", got, err)
	}
	if got, err := registry.Get(ctx, "abc"); err != nil || got != sub {
		t.Fatalf("get: %+v, %v", got, err)
	}
	if got, err := registry.List(ctx, "hw"); err != nil || len(got) != 1 || got[0] != sub {
		t.Fatalf("list: %+v, %v", got, err)
	}
	if got, err := analysis.Run(ctx, sub); err != nil || got.ID != "abc" || !got.Success {
		t.Fatalf("run: %+v, %v", got, err)
	}
	if got, err := analysis.Report(ctx, "abc"); err != nil || got.Status != "PASSED" {
		t.Fatalf("report: %+v, %v", got, err)
	}
	if got, err := analysis.Reports(ctx, "hw"); err != nil || len(got) != 1 || got[0].ID != "abc" {
		t.Fatalf("reports: %+v, %v", got, err)
	}
}
