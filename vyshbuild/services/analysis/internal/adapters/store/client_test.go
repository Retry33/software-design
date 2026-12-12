package store

import (
	"bytes"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"vyshbuild/internal/remote"
	"vyshbuild/internal/web"
)

func TestReadArtifact(t *testing.T) {
	data := []byte{0, 255, 42}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /artifacts/hash", func(w http.ResponseWriter, r *http.Request) { w.Write(data) })
	mux.HandleFunc("GET /artifacts/missing", func(w http.ResponseWriter, r *http.Request) {
		web.Fail(w, &web.Problem{Status: 404, Code: "artifact_missing", Message: "missing"})
	})
	server := httptest.NewServer(mux)
	defer server.Close()
	c := Client{HTTP: remote.New("store", server.URL, 2*time.Second)}
	if got, err := c.Read(t.Context(), "hash"); err != nil || !bytes.Equal(got, data) {
		t.Fatalf("%v: %v", got, err)
	}
	var p *web.Problem
	if _, err := c.Read(t.Context(), "missing"); !errors.As(err, &p) || p.Status != 404 || p.Code != "artifact_missing" {
		t.Fatalf("missing file: %v", err)
	}
}
