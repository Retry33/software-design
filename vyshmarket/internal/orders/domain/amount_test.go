package domain_test

import (
	"errors"
	"math"
	"testing"

	"github.com/Retry33/software-design/vyshmarket/internal/orders/domain"
)

func TestAmount(t *testing.T) {
	for _, raw := range []int64{1, 100, math.MaxInt64} {
		amount, err := domain.NewAmount(raw)
		if err != nil || amount.Value() != raw {
			t.Fatalf("NewAmount: got %d,%v, want %d", amount.Value(), err, raw)
		}
	}
	for _, raw := range []int64{0, -1, math.MinInt64} {
		if _, err := domain.NewAmount(raw); !errors.Is(err, domain.ErrInvalidAmount) {
			t.Errorf("NewAmount(%d): %v", raw, err)
		}
	}
}
