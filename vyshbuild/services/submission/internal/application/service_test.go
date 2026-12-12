package application

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"vyshbuild/services/submission/internal/domain"
)

type repository struct {
	saved domain.Submission
	err   error
}

func (r *repository) InsertOrGet(ctx context.Context, in domain.Submission) (domain.Submission, error) {
	if r.err != nil {
		return domain.Submission{}, r.err
	}
	if r.saved.ID == "" {
		r.saved = in
		r.saved.SubmittedAt = time.Unix(42, 0)
	}
	return r.saved, nil
}

func (r *repository) Get(ctx context.Context, id string) (domain.Submission, error) {
	if id != r.saved.ID {
		return domain.Submission{}, ErrMissing
	}
	return r.saved, r.err
}

func (r *repository) List(ctx context.Context, assignment string) ([]domain.Submission, error) {
	if assignment == r.saved.Assignment {
		return []domain.Submission{r.saved}, r.err
	}
	return nil, r.err
}

func TestRegistrationAndReplay(t *testing.T) {
	ctx := t.Context()
	repo := &repository{}
	s := Service{Repo: repo}
	in := domain.Submission{ID: uuid.NewString(), Student: "alice", Assignment: "hw", Artifact: strings.Repeat("a", 64), Filename: "hw.zip"}
	saved, err := s.Register(ctx, in)
	if err != nil || saved.SubmittedAt.IsZero() || saved.ID != in.ID {
		t.Fatalf("save: %+v %v", saved, err)
	}
	if got, err := s.Register(ctx, in); err != nil || got != saved {
		t.Fatalf("replay: %+v %v", got, err)
	}
	for _, change := range []func(*domain.Submission){
		func(s *domain.Submission) { s.Student = "bob" },
		func(s *domain.Submission) { s.Assignment = "other" },
		func(s *domain.Submission) { s.Artifact = strings.Repeat("b", 64) },
		func(s *domain.Submission) { s.Filename = "new.zip" },
	} {
		other := in
		change(&other)
		if _, err := s.Register(ctx, other); !errors.Is(err, ErrConflict) {
			t.Errorf("conflicting input %+v: %v", other, err)
		}
	}
	if got, err := s.Get(ctx, in.ID); err != nil || got != saved {
		t.Fatalf("get: %+v %v", got, err)
	}
	if got, err := s.List(ctx, in.Assignment); err != nil || len(got) != 1 || got[0] != saved {
		t.Fatalf("list: %+v %v", got, err)
	}
	repo.err = errors.New("offline")
	if _, err := s.Register(ctx, in); !errors.Is(err, repo.err) {
		t.Fatalf("repository failure: %v", err)
	}
	if _, err := s.Register(ctx, domain.Submission{}); !errors.Is(err, ErrInvalid) {
		t.Fatalf("invalid input must be rejected before persistence: %v", err)
	}
}
