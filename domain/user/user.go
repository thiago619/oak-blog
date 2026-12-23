package user

import "github.com/thiago619/oak-blog/domain/vo"

type User struct {
	Name     vo.Name
	Username vo.Username
}

func NewUser(username vo.Username, name vo.Name) (User, error) {
	return User{Name: name, Username: username}, nil
}
