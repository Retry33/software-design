package domain

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

type UserID struct {
	value string
}

func NewUserID(value string) (UserID, error) {
	value = strings.TrimSpace(value)
	if value == "" || !utf8.ValidString(value) || utf8.RuneCountInString(value) > 128 ||
		strings.IndexFunc(value, unicode.IsControl) >= 0 {
		return UserID{}, ErrInvalidUserID
	}
	return UserID{value: value}, nil
}

func (id UserID) Value() string {
	return id.value
}
