package vo

import (
	"errors"
	"strings"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
)

var (
	ErrNameWithInvalidCharacters = errors.New("The name contains invalid characters")
	ErrNameTooLong               = errors.New("The name has more than 50 characters")
	ErrNameEmpty                 = errors.New("Name cannot be empty")
)

type Name struct {
	value string
}

func (n Name) String() string {
	return n.value
}

func NewName(name string) (Name, error) {
	var valid = utf8.ValidString(name)
	if !valid {
		return Name{}, ErrNameWithInvalidCharacters
	}
	var normalized = norm.NFC.String(name)
	var charCount = utf8.RuneCountInString(normalized)
	if charCount > 50 {
		return Name{}, ErrNameTooLong
	}
	var stripped = strings.TrimSpace(normalized)

	for _, r := range stripped {
		if isForbiddenRune(r) {
			return Name{}, ErrForbiddenRune
		}
	}
	if stripped == "" {
		return Name{}, ErrNameEmpty
	}
	return Name{value: stripped}, nil
}
