package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"

	"vyshbuild/services/analysis/internal/application"
	"vyshbuild/services/analysis/internal/domain"
)

type source struct{}

func (source) Read(ctx context.Context, id string) ([]byte, error) { return []byte("bad archive"), nil }

type repository struct {
	saved domain.Report
	err   error
}

func (r *repository) Find(ctx context.Context, id string) (domain.Report, bool, error) {
	return r.saved, r.saved.Submission == id, r.err
}

func (r *repository) Save(ctx context.Context, v domain.Report) (domain.Report, error) {
	r.saved = v
	return v, nil
}

func (r *repository) List(ctx context.Context, assignment string) ([]domain.Report, error) {
	if r.saved.Assignment != assignment {
		return nil, errors.New("wrong assignment")
	}
	return []domain.Report{r.saved}, r.err
}

func TestReportEndpoints(t *testing.T) {
	repo := &repository{}
	mux := Routes(application.Service{Files: source{}, Reports: repo})
	id := uuid.NewString()
	payload := `{"id":"` + id + `","assignment_id":"hw","artifact_id":"` + strings.Repeat("a", 64) + `"}`
	call := func(method, path, body string, status int, contains string) {
		t.Helper()
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest(method, path, strings.NewReader(body)))
		if w.Code != status || !json.Valid(w.Body.Bytes()) || !strings.Contains(w.Body.String(), contains) {
			t.Fatalf("%s %s: %d %s", method, path, w.Code, w.Body)
		}
	}
	call("POST", "/reports", "{", 400, "invalid_input")
	call("POST", "/reports", "{}", 400, "invalid_input")
	call("GET", "/reports/bad", "", 400, "invalid_input")
	call("GET", "/reports/"+id, "", 404, "report_missing")
	call("POST", "/reports", payload, 200, "FAILED")
	call("GET", "/reports/"+id, "", 200, id)
	call("GET", "/assignments/hw/reports", "", 200, id)
	repo.err = errors.New("database down")
	call("POST", "/reports", payload, 500, "internal_error")
	call("GET", "/reports/"+id, "", 500, "internal_error")
	call("GET", "/assignments/hw/reports", "", 500, "internal_error")
}
