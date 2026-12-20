package worker_test

import (
	"context"
	"errors"
	"testing"

	"github.com/Retry33/software-design/vyshmarket/internal/platform/worker"
)

func TestPollStopsOnError(t *testing.T) {
	failure := errors.New("query failed")
	calls := 0
	err := worker.Poll(t.Context(), func(ctx context.Context) (bool, error) {
		calls++
		if calls == 1 {
			return true, nil
		}
		return false, failure
	})
	if !errors.Is(err, failure) || calls != 2 {
		t.Fatalf("calls=%d, error=%v", calls, err)
	}
}

func TestCancellationStopsIdleWorker(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	calls := 0
	worker.Retry(ctx, "test", func(ctx context.Context) error {
		return worker.Poll(ctx, func(ctx context.Context) (bool, error) {
			calls++
			cancel()
			return false, nil
		})
	})
	if calls != 1 {
		t.Fatalf("worker ran %d times", calls)
	}
}
