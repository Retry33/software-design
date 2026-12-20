package worker

import (
	"context"
	"log/slog"
	"time"
)

func Retry(ctx context.Context, name string, run func(context.Context) error) {
	for ctx.Err() == nil {
		err := run(ctx)
		if ctx.Err() != nil {
			return
		}
		slog.Error("retrying worker", "worker", name, "error", err)
		wait(ctx, time.Second)
	}
}

func Poll(ctx context.Context, next func(context.Context) (bool, error)) error {
	for ctx.Err() == nil {
		processed, err := next(ctx)
		if err != nil {
			return err
		}
		if !processed {
			wait(ctx, 200*time.Millisecond)
		}
	}
	return ctx.Err()
}

func wait(ctx context.Context, duration time.Duration) {
	select {
	case <-ctx.Done():
	case <-time.After(duration):
	}
}
