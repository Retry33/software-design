package postgres

import (
	"context"
	_ "embed"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"vyshbuild/services/submission/internal/application"
	"vyshbuild/services/submission/internal/domain"
)

//go:embed schema.sql
var Schema string

type Repository struct{ Pool *pgxpool.Pool }

const columns = "id::text,student_id,assignment_id,artifact_id,filename,submitted_at"

func (r Repository) InsertOrGet(ctx context.Context, s domain.Submission) (domain.Submission, error) {
	_, err := r.Pool.Exec(ctx, `INSERT INTO submissions(id,student_id,assignment_id,artifact_id,filename)
VALUES($1,$2,$3,$4,$5) ON CONFLICT(id) DO NOTHING`, s.ID, s.Student, s.Assignment, s.Artifact, s.Filename)
	if err != nil {
		return s, err
	}
	return r.Get(ctx, s.ID)
}

func (r Repository) Get(ctx context.Context, id string) (domain.Submission, error) {
	var s domain.Submission
	err := r.Pool.QueryRow(ctx, "SELECT "+columns+" FROM submissions WHERE id=$1", id).Scan(
		&s.ID, &s.Student, &s.Assignment, &s.Artifact, &s.Filename, &s.SubmittedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return s, application.ErrMissing
	}
	return s, err
}

func (r Repository) List(ctx context.Context, assignment string) ([]domain.Submission, error) {
	rows, err := r.Pool.Query(ctx, "SELECT "+columns+" FROM submissions WHERE assignment_id=$1 ORDER BY submitted_at DESC,id", assignment)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[domain.Submission])
}
