package domain_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/Retry33/software-design/vyshmarket/internal/orders/domain"
)

func TestOrderID(t *testing.T) {
	id := domain.GenerateOrderID()
	parsed, err := domain.NewOrderID(strings.ToUpper(id.Value()))
	if err != nil || parsed != id {
		t.Fatalf("NewOrderID: got %v, %v, want %v", parsed, err, id)
	}
	for _, raw := range []string{"", "x", "00000000-0000-0000-0000-000000000000", strings.ReplaceAll(id.Value(), "-", ""), "{" + id.Value() + "}"} {
		if _, err := domain.NewOrderID(raw); !errors.Is(err, domain.ErrInvalidOrderID) {
			t.Errorf("NewOrderID(%q): %v", raw, err)
		}
	}
}
