package vo

import (
	"errors"
	"unicode"
)

var ErrForbiddenRune = errors.New("Invalid UTF-8 character")

func isForbiddenRune(r rune) bool {
	if unicode.Is(unicode.Cc, r) {
		return true
	}
	switch r {
	case '\u200B',
		'\u200C',
		'\u200D',
		'\u200E',
		'\u200F',
		'\u202A',
		'\u202B',
		'\u202C',
		'\u202D',
		'\u202E',
		'\u2060',
		'\u2066',
		'\u2067',
		'\u2068',
		'\u2069',
		'\uFEFF':
		return true
	}
	return false
}

func isAlphanumericLowercase(r rune) bool {

	if !((r >= 'a' && r <= 'z') || (r >= '0' && r <= '9')) {
		return false
	}

	return true
}
