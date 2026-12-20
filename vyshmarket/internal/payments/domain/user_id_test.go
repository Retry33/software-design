package domain_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/Retry33/software-design/vyshmarket/internal/payments/domain"
)

func TestNewUserID(t *testing.T) {
	limit := strings.Repeat("я", 128)
	tests := []struct {
		name, input, want string
		wantErr           error
	}{
		{"trim whitespace", " Иван ", "Иван", nil},
		{"maximum length", limit, limit, nil},
		{"too long", limit + "я", "", domain.ErrInvalidUserID},
		{"blank", "  ", "", domain.ErrInvalidUserID},
		{"control character", "ab\x00c", "", domain.ErrInvalidUserID},
		{"malformed UTF-8", "\xff", "", domain.ErrInvalidUserID},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			id, err := domain.NewUserID(tt.input)
			if !errors.Is(err, tt.wantErr) || id.Value() != tt.want {
				t.Fatalf("got (%q, %v), want (%q, %v)", id.Value(), err, tt.want, tt.wantErr)
			}
		})
	}
}
