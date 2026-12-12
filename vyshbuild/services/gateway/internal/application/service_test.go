package application

import (
	"context"
	"errors"
	"reflect"
	"testing"
)

// Record the order of remote calls and fail at the requested step.
type backend struct {
	calls   []string
	failAt  string
	items   []Submission
	reports []Report
}

var errUnavailable = errors.New("unavailable")

func (b *backend) call(step string) error {
	b.calls = append(b.calls, step)
	if step == b.failAt {
		return errUnavailable
	}
	return nil
}

func (b *backend) Save(ctx context.Context, data []byte) (string, error) {
	return "hash", b.call("save")
}

func (b *backend) Register(ctx context.Context, in Submission) (Submission, error) {
	if in.Artifact != "hash" {
		return Submission{}, errors.New("missing artifact")
	}
	in.ID = "saved"
	return in, b.call("register")
}

func (b *backend) Get(ctx context.Context, id string) (Submission, error) {
	return Submission{ID: id, Artifact: "hash"}, b.call("get")
}

func (b *backend) List(ctx context.Context, assignment string) ([]Submission, error) {
	return b.items, b.call("list")
}

func (b *backend) Run(ctx context.Context, s Submission) (Report, error) {
	return Report{ID: s.ID, Status: "PASSED", Success: true}, b.call("analyze")
}

func (b *backend) Report(ctx context.Context, id string) (Report, error) {
	return Report{ID: id}, b.call("report")
}

func (b *backend) Reports(ctx context.Context, assignment string) ([]Report, error) {
	return b.reports, b.call("reports")
}

func TestSubmissionWorkflow(t *testing.T) {
	for _, tc := range []struct {
		name, failAt string
		retry        bool
		calls        []string
		savedID      string
	}{
		{"success", "", false, []string{"save", "register", "analyze"}, "saved"},
		{"store down", "save", false, []string{"save"}, ""},
		{"registry down", "register", false, []string{"save", "register"}, ""},
		{"analysis down", "analyze", false, []string{"save", "register", "analyze"}, "saved"},
		{"retry", "", true, []string{"get", "analyze"}, "existing"},
		{"missing on retry", "get", true, []string{"get"}, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b := &backend{failAt: tc.failAt}
			s := Service{Files: b, Registry: b, Analysis: b}
			var result Result
			var err error
			if tc.retry {
				result, err = s.Retry(t.Context(), "existing")
			} else {
				result, err = s.Submit(t.Context(), Submission{Student: "alice"}, []byte("file"))
			}
			if !reflect.DeepEqual(b.calls, tc.calls) || result.Submission.ID != tc.savedID {
				t.Fatalf("calls %v, result %+v", b.calls, result)
			}
			if tc.failAt != "" {
				if !errors.Is(err, errUnavailable) || result.Report != nil {
					t.Fatalf("result %+v, error %v", result, err)
				}
			} else if err != nil || result.Report == nil || result.Report.ID != tc.savedID || result.Status != "PASSED" {
				t.Fatalf("result %+v, error %v", result, err)
			}
		})
	}
}

func TestSummaryMatchesByIDAndPreservesOrder(t *testing.T) {
	b := &backend{
		items:   []Submission{{ID: "a"}, {ID: "b"}, {ID: "c"}},
		reports: []Report{{ID: "c", Status: "FAILED"}, {ID: "unknown", Success: true}, {ID: "a", Success: true, Status: "PASSED"}},
	}
	s := Service{Registry: b, Analysis: b}
	got, err := s.Summary(t.Context(), "hw-3")
	if err != nil || got.Assignment != "hw-3" || got.Passed != 1 || got.Failed != 1 || got.Pending != 1 || len(got.Items) != 3 {
		t.Fatalf("summary %+v, error %v", got, err)
	}
	for i, status := range []string{"PASSED", "PENDING", "FAILED"} {
		item := got.Items[i]
		if item.Submission.ID != b.items[i].ID || item.Status != status || (item.Report == nil) != (status == "PENDING") {
			t.Errorf("row %d: %+v", i, item)
		}
	}
}

func TestSummaryFailureDoesNotInventPendingResults(t *testing.T) {
	for _, step := range []string{"list", "reports"} {
		b := &backend{failAt: step, items: []Submission{{ID: "a"}}}
		got, err := (Service{Registry: b, Analysis: b}).Summary(t.Context(), "hw")
		if !errors.Is(err, errUnavailable) || len(got.Items) != 0 || b.calls[len(b.calls)-1] != step {
			t.Fatalf("%s: %+v, calls %v, error %v", step, got, b.calls, err)
		}
	}
}
