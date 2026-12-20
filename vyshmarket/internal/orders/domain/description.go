package domain

import (
	"strings"
	"unicode/utf8"
)

type Description struct {
	value string
}

func NewDescription(value string) (Description, error) {
	value = strings.TrimSpace(value)
	if value == "" || !utf8.ValidString(value) || utf8.RuneCountInString(value) > 500 ||
		strings.ContainsRune(value, 0) {
		return Description{}, ErrInvalidDescription
	}
	return Description{value: value}, nil
}

func (d Description) Value() string {
	return d.value
}
