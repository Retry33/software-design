package domain_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/Retry33/software-design/vyshmarket/internal/orders/domain"
)

func TestDescription(t *testing.T) {
	for _, raw := range []string{"x", "Первый\nВторой", strings.Repeat("ё", 500)} {
		value, err := domain.NewDescription(" " + raw + " ")
		if err != nil || value.Value() != raw {
			t.Fatalf("NewDescription: got %q, %v, want %q", value.Value(), err, raw)
		}
	}
	for _, raw := range []string{"", "  ", "a\x00b", "\xff", strings.Repeat("ё", 501)} {
		if _, err := domain.NewDescription(raw); !errors.Is(err, domain.ErrInvalidDescription) {
			t.Errorf("NewDescription(%q): %v", raw, err)
		}
	}
}
