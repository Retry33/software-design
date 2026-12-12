package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"

	"vyshbuild/services/submission/internal/application"
	"vyshbuild/services/submission/internal/domain"
)

type registry struct {
	record domain.Submission
	err    error
}

func (r *registry) InsertOrGet(ctx context.Context, in domain.Submission) (domain.Submission, error) {
	if r.record.ID == "" {
		r.record = in
	}
	return r.record, r.err
}

func (r *registry) Get(ctx context.Context, id string) (domain.Submission, error) {
	if id != r.record.ID {
		return domain.Submission{}, application.ErrMissing
	}
	return r.record, r.err
}

func (r *registry) List(ctx context.Context, assignment string) ([]domain.Submission, error) {
	if assignment != r.record.Assignment {
		return nil, errors.New("wrong assignment")
	}
	return []domain.Submission{r.record}, r.err
}

func TestSubmissionEndpoints(t *testing.T) {
	store := &registry{}
	handler := Routes(application.Service{Repo: store})
	id := uuid.NewString()
	payload := `{"id":"` + id + `","student_id":"alice","assignment_id":"hw","artifact_id":"` + strings.Repeat("b", 64) + `","filename":"hw.zip"}`
	call := func(method, path, body string, status int, contains string) {
		t.Helper()
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, httptest.NewRequest(method, path, strings.NewReader(body)))
		if w.Code != status || !json.Valid(w.Body.Bytes()) || !strings.Contains(w.Body.String(), contains) {
			t.Fatalf("%s %s: %d %s", method, path, w.Code, w.Body)
		}
	}
	call("POST", "/submissions", "{", 400, "invalid_input")
	call("POST", "/submissions", "{}", 400, "invalid_input")
	call("POST", "/submissions", payload, 201, id)
	call("POST", "/submissions", strings.Replace(payload, "alice", "bob", 1), 409, "id_conflict")
	call("GET", "/submissions/bad", "", 400, "invalid_input")
	call("GET", "/submissions/"+uuid.NewString(), "", 404, "unknown_submission")
	call("GET", "/submissions/"+id, "", 200, "alice")
	call("GET", "/assignments/hw/submissions", "", 200, id)
	store.err = errors.New("offline")
	call("POST", "/submissions", payload, 500, "internal_error")
	call("GET", "/submissions/"+id, "", 500, "internal_error")
	call("GET", "/assignments/hw/submissions", "", 500, "internal_error")
}
