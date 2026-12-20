package domain_test

import (
	"errors"
	"math"
	"testing"

	"github.com/Retry33/software-design/vyshmarket/internal/payments/domain"
)

func TestMoneyRequiresPositiveKopecks(t *testing.T) {
	for _, value := range []int64{math.MinInt64, -1, 0} {
		if _, err := domain.NewMoney(value); !errors.Is(err, domain.ErrInvalidAmount) {
			t.Errorf("NewMoney(%d): %v", value, err)
		}
	}
	for _, value := range []int64{1, 12345, math.MaxInt64} {
		if got := mustMoney(t, value).Value(); got != value {
			t.Errorf("got %d, want %d", got, value)
		}
	}
}
