package usecase

import (
	"context"
	"fmt"

	"github.com/Victor118/ads-kafka/users/internal/cmd/users-api/domain"
	"github.com/Victor118/ads-kafka/users/internal/cmd/users-api/usecase/ports"
	"github.com/google/uuid"
)

type (
	CreateUserFunc func(ctx context.Context, request CreateUserRequest) (string, error)

	CreateUserRequest struct {
		Nickname string
	}

	createUser struct {
		usersRepo ports.Users
	}
)

func NewCreateUserFunc(users ports.Users) CreateUserFunc {
	return createUser{usersRepo: users}.createUser
}

func (c createUser) createUser(ctx context.Context, request CreateUserRequest) (string, error) {
	user := domain.User{UserID: uuid.NewString(), Nickname: request.Nickname}
	if err := c.usersRepo.CreateUser(ctx, user); err != nil {
		return "", fmt.Errorf("unable to create user: %w", err)
	}
	return user.UserID, nil
}
