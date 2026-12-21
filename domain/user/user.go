package user

import "github.com/thiago619/oak-blog/domain/vo"

type User struct {
	Name     vo.Name
	Username string
}

func NewUser(username string, name vo.Name) (User, error) {
	if username == "" {
		return User{}, ErrInvalidUserName
	}
	return User{Name: name, Username: username}, nil
}
