package vo

import (
	"errors"
	"unicode/utf8"
)

var (
	ErrUsernameTooLong              = errors.New("The username has more than 20 characters")
	ErrUsernameTooShort             = errors.New("The username has less than 3 characters")
	ErrUsernameWithInvalidCharacter = errors.New("The username must contains only lowercase characters or numbers")
)

type Username struct {
	value string
}

func (u Username) String() string {
	return u.value
}

func NewUsername(username string) (Username, error) {
	if utf8.RuneCountInString(username) > 20 {
		return Username{}, ErrUsernameTooLong
	}
	if utf8.RuneCountInString(username) < 3 {
		return Username{}, ErrUsernameTooShort
	}
	for _, r := range username {
		if !isAlphanumericLowercase(r) {
			return Username{}, ErrUsernameWithInvalidCharacter
		}
	}
	return Username{value: username}, nil
}
