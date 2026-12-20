package domain_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/Retry33/software-design/vyshmarket/internal/payments/domain"
)

func TestOrderIDCanonicalizesUUID(t *testing.T) {
	id, err := domain.NewOrderID(strings.ToUpper(orderID))
	if err != nil || id.Value() != orderID {
		t.Fatalf("got (%q, %v), want %q", id.Value(), err, orderID)
	}
}

func TestOrderIDRejectsInvalidUUID(t *testing.T) {
	for _, value := range []string{"", "abc", strings.ReplaceAll(orderID, "-", ""), "00000000-0000-0000-0000-000000000000"} {
		if _, err := domain.NewOrderID(value); !errors.Is(err, domain.ErrInvalidOrderID) {
			t.Errorf("NewOrderID(%q): %v", value, err)
		}
	}
}
