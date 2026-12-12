package store

import (
	"context"

	"vyshbuild/internal/remote"
)

type Client struct{ HTTP remote.Client }

func (c Client) Read(ctx context.Context, id string) ([]byte, error) {
	var data []byte
	err := c.HTTP.Do(ctx, "GET", "/artifacts/"+id, nil, &data)
	return data, err
}
