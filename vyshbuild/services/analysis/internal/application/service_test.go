package application

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"vyshbuild/services/analysis/internal/domain"
)

type files struct {
	reads int
	err   error
}

func (f *files) Read(ctx context.Context, id string) ([]byte, error) {
	f.reads++
	if id != "hash" {
		return nil, errors.New("wrong artifact id")
	}
	return []byte("not zip"), f.err
}

type reports struct {
	saved            domain.Report
	findErr, saveErr error
}

func (r *reports) Find(ctx context.Context, id string) (domain.Report, bool, error) {
	return r.saved, r.saved.Submission == id, r.findErr
}

func (r *reports) Save(ctx context.Context, report domain.Report) (domain.Report, error) {
	if r.saveErr != nil {
		return domain.Report{}, r.saveErr
	}
	r.saved = report
	return report, nil
}

func (r *reports) List(ctx context.Context, assignment string) ([]domain.Report, error) {
	if r.saved.Assignment != assignment {
		return nil, nil
	}
	return []domain.Report{r.saved}, nil
}

func TestFailedCheckIsSavedAndReused(t *testing.T) {
	repo := &reports{}
	source := &files{}
	s := Service{Files: source, Reports: repo}
	ctx := t.Context()
	got, err := s.Run(ctx, "id", "hw", "hash")
	if err != nil || got.Status != "FAILED" || got.Success || len(got.Checks) != 1 || got.Checks[0].Name != "ZIP" || got.Created.IsZero() {
		t.Fatalf("report %+v, error %v", got, err)
	}
	source.err = errors.New("store offline")
	replay, err := s.Run(ctx, "id", "hw", "hash")
	if err != nil || source.reads != 1 || !reflect.DeepEqual(replay, got) {
		t.Fatalf("replay %+v, reads %d, error %v", replay, source.reads, err)
	}
	if saved, ok, err := s.Find(ctx, "id"); err != nil || !ok || !reflect.DeepEqual(saved, got) {
		t.Fatalf("find: %+v %v", saved, err)
	}
	if rows, err := s.List(ctx, "hw"); err != nil || len(rows) != 1 || !reflect.DeepEqual(rows[0], got) {
		t.Fatalf("list: %+v %v", rows, err)
	}
}

func TestInfrastructureFailureLeavesNoReport(t *testing.T) {
	offline := errors.New("offline")
	for _, step := range []string{"find", "read", "save"} {
		t.Run(step, func(t *testing.T) {
			repo := &reports{}
			source := &files{}
			switch step {
			case "find":
				repo.findErr = offline
			case "read":
				source.err = offline
			case "save":
				repo.saveErr = offline
			}
			s := Service{Files: source, Reports: repo}
			_, err := s.Run(t.Context(), "id", "hw", "hash")
			if !errors.Is(err, offline) || repo.saved.Submission != "" || (step == "find" && source.reads != 0) {
				t.Fatalf("saved %+v, reads %d, err %v", repo.saved, source.reads, err)
			}
		})
	}
}
