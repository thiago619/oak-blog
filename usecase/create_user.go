package usecase

import (
	"context"

	"github.com/thiago619/oak-blog/domain/ports"
	"github.com/thiago619/oak-blog/domain/user"
	"github.com/thiago619/oak-blog/domain/vo"
)

type CreateUserInput struct {
	Name     string
	Username string
}

type CreateUserOutput struct {
	Id       uint64
	Name     string
	Username string
}

type CreateUserUseCase struct {
	userRepository ports.UserRepository
}

func (createUserUseCase CreateUserUseCase) Execute(ctx context.Context, input CreateUserInput) (CreateUserOutput, error) {
	username, err := vo.NewUsername(input.Username)
	if err != nil {
		return CreateUserOutput{}, err
	}
	name, err := vo.NewName(input.Name)
	if err != nil {
		return CreateUserOutput{}, err
	}
	user, err := user.NewUser(username, name)
	if err != nil {
		return CreateUserOutput{}, err
	}

	persisted_user, err := createUserUseCase.userRepository.CreateUser(ctx, user)
	if err != nil {
		return CreateUserOutput{}, err
	}

	return CreateUserOutput{
		Name:     persisted_user.Name().String(),
		Username: persisted_user.Username().String(),
		Id:       persisted_user.Id(),
	}, nil
}

func NewCreateUserUseCase(ur ports.UserRepository) CreateUserUseCase {
	return CreateUserUseCase{
		userRepository: ur,
	}
}
