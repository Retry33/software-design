package postgres

import (
	"context"
	_ "embed"

	"github.com/jackc/pgx/v5/pgxpool"

	"vyshbuild/services/store/internal/domain"
)

//go:embed schema.sql
var Schema string

type Catalog struct{ Pool *pgxpool.Pool }

func (c Catalog) Register(ctx context.Context, a domain.Artifact) error {
	_, err := c.Pool.Exec(ctx, "INSERT INTO artifacts(id,size) VALUES($1,$2) ON CONFLICT DO NOTHING", a.ID, a.Size)
	return err
}

func (c Catalog) Exists(ctx context.Context, id string) (bool, error) {
	var exists bool
	err := c.Pool.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM artifacts WHERE id=$1)", id).Scan(&exists)
	return exists, err
}
