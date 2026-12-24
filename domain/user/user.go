package user

import "github.com/thiago619/oak-blog/domain/vo"

type User struct {
	id       uint64
	name     vo.Name
	username vo.Username
}

func NewUser(username vo.Username, name vo.Name) (User, error) {
	return User{name: name, username: username}, nil
}

func (u User) Id() uint64            { return u.id }
func (u User) Name() vo.Name         { return u.name }
func (u User) Username() vo.Username { return u.username }
