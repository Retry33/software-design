package domain_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/Retry33/software-design/vyshmarket/internal/orders/domain"
)

func TestUserID(t *testing.T) {
	for _, raw := range []string{"a", strings.Repeat("ж", 128)} {
		id, err := domain.NewUserID(" " + raw + " ")
		if err != nil || id.Value() != raw {
			t.Fatalf("NewUserID: got %q, %v, want %q", id.Value(), err, raw)
		}
	}
	for _, raw := range []string{"", "  ", "abc\tdef", "ab\x00c", "\xff", strings.Repeat("ю", 129)} {
		if _, err := domain.NewUserID(raw); !errors.Is(err, domain.ErrInvalidUserID) {
			t.Errorf("NewUserID(%q): %v", raw, err)
		}
	}
}
