package application

import (
	"context"

	"vyshbuild/services/analysis/internal/domain"
)

type Artifacts interface {
	Read(context.Context, string) ([]byte, error)
}

type Reports interface {
	Find(context.Context, string) (domain.Report, bool, error)
	Save(context.Context, domain.Report) (domain.Report, error)
	List(context.Context, string) ([]domain.Report, error)
}

type Service struct {
	Files   Artifacts
	Reports Reports
	Rules   []domain.Rule
}

func (s Service) Run(ctx context.Context, id, assignment, artifact string) (domain.Report, error) {
	saved, ok, err := s.Reports.Find(ctx, id)
	if err != nil || ok {
		return saved, err
	}
	data, err := s.Files.Read(ctx, artifact)
	if err != nil {
		return saved, err
	}
	report := domain.Analyze(id, assignment, data, s.Rules)
	return s.Reports.Save(ctx, report)
}

func (s Service) Find(ctx context.Context, id string) (domain.Report, bool, error) {
	return s.Reports.Find(ctx, id)
}

func (s Service) List(ctx context.Context, assignment string) ([]domain.Report, error) {
	return s.Reports.List(ctx, assignment)
}
