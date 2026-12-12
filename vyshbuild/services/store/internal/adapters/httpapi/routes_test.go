package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http/httptest"
	"testing"

	"vyshbuild/internal/remote"
	"vyshbuild/services/store/internal/adapters/filesystem"
	"vyshbuild/services/store/internal/application"
	"vyshbuild/services/store/internal/domain"
)

type catalog struct {
	item domain.Artifact
	err  error
}

func (c *catalog) Register(ctx context.Context, a domain.Artifact) error { c.item = a; return c.err }
func (c *catalog) Exists(ctx context.Context, id string) (bool, error)   { return c.item.ID == id, c.err }

func TestArtifactEndpoints(t *testing.T) {
	c := &catalog{}
	mux := Routes(application.Service{Files: filesystem.Directory(t.TempDir()), Catalog: c})
	call := func(method, path string, data []byte, status int) *httptest.ResponseRecorder {
		t.Helper()
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest(method, path, bytes.NewReader(data)))
		if w.Code != status {
			t.Fatalf("%s %s: %d %s", method, path, w.Code, w.Body)
		}
		return w
	}
	data := []byte{0, 255, 42}
	w := call("POST", "/artifacts", data, 201)
	var a domain.Artifact
	if err := json.Unmarshal(w.Body.Bytes(), &a); err != nil || a != domain.Identify(data) {
		t.Fatalf("artifact %+v: %v", a, err)
	}
	w = call("GET", "/artifacts/"+a.ID, nil, 200)
	if !bytes.Equal(w.Body.Bytes(), data) || w.Header().Get("Content-Type") != "application/octet-stream" {
		t.Fatal("invalid binary response")
	}
	call("GET", "/artifacts/unknown", nil, 404)
	call("POST", "/artifacts", make([]byte, remote.MaxFile+1), 413)
	c.err = errors.New("database down")
	call("GET", "/artifacts/"+a.ID, nil, 500)
	call("POST", "/artifacts", data, 500)
}
