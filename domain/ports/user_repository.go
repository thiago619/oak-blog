package ports

import (
	"context"

	"github.com/thiago619/oak-blog/domain/user"
)

type UserRepository interface {
	CreateUser(ctx context.Context, u user.User) (user.User, error)
	SaveUser(ctx context.Context, u user.User) error
	DeleteUser(ctx context.Context, id uint64) error
	GetUserById(ctx context.Context, id uint64) (user.User, error)
}
