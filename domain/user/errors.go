package user

import "errors"

var (
	ErrInvalidName     = errors.New("The user has a invalid name")
	ErrInvalidUserName = errors.New("The user has a invalid username")
)
