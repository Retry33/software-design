package postgres

import (
	"context"
	_ "embed"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"vyshbuild/services/analysis/internal/domain"
)

//go:embed schema.sql
var Schema string

type Repository struct{ Pool *pgxpool.Pool }

func (r Repository) Find(ctx context.Context, id string) (domain.Report, bool, error) {
	var report domain.Report
	err := r.Pool.QueryRow(ctx, "SELECT report FROM reports WHERE submission_id=$1", id).Scan(&report)
	if errors.Is(err, pgx.ErrNoRows) {
		return report, false, nil
	}
	return report, err == nil, err
}

func (r Repository) Save(ctx context.Context, report domain.Report) (domain.Report, error) {
	_, err := r.Pool.Exec(ctx, "INSERT INTO reports VALUES($1,$2,$3) ON CONFLICT DO NOTHING", report.Submission, report.Assignment, report)
	if err != nil {
		return report, err
	}
	saved, _, err := r.Find(ctx, report.Submission)
	return saved, err
}

func (r Repository) List(ctx context.Context, assignment string) ([]domain.Report, error) {
	rows, err := r.Pool.Query(ctx, "SELECT report FROM reports WHERE assignment_id=$1", assignment)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[domain.Report])
}
