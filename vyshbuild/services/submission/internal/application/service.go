package application

import (
	"context"
	"errors"

	"vyshbuild/services/submission/internal/domain"
)

var ErrConflict = errors.New("key already used")
var ErrInvalid = errors.New("invalid submission")
var ErrMissing = errors.New("submission not found")

type Repository interface {
	InsertOrGet(context.Context, domain.Submission) (domain.Submission, error)
	Get(context.Context, string) (domain.Submission, error)
	List(context.Context, string) ([]domain.Submission, error)
}

type Service struct{ Repo Repository }

func (s Service) Register(ctx context.Context, in domain.Submission) (domain.Submission, error) {
	if !in.Valid() {
		return in, ErrInvalid
	}
	saved, err := s.Repo.InsertOrGet(ctx, in)
	if err != nil {
		return saved, err
	}
	if saved.Artifact != in.Artifact || saved.Student != in.Student || saved.Assignment != in.Assignment || saved.Filename != in.Filename {
		return saved, ErrConflict
	}
	return saved, nil
}

func (s Service) Get(ctx context.Context, id string) (domain.Submission, error) {
	return s.Repo.Get(ctx, id)
}

func (s Service) List(ctx context.Context, assignment string) ([]domain.Submission, error) {
	return s.Repo.List(ctx, assignment)
}
