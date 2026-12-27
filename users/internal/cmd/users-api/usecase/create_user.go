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
		usersRepo      ports.Users
		eventPublisher ports.EventPublisher
	}
)

func NewCreateUserFunc(users ports.Users, eventPublisher ports.EventPublisher) CreateUserFunc {
	return createUser{usersRepo: users, eventPublisher: eventPublisher}.createUser
}

func (c createUser) createUser(ctx context.Context, request CreateUserRequest) (string, error) {
	user, err := domain.NewUser(uuid.NewString(), request.Nickname)
	if err != nil {
		return "", err
	}
	if err := c.usersRepo.CreateUser(ctx, user); err != nil {
		return "", fmt.Errorf("unable to create user: %w", err)
	}
	event := domain.UserCreated{UserID: user.UserID, Nickname: user.Nickname}
	if err := c.eventPublisher.PublishUserCreated(ctx, event); err != nil {
		return "", fmt.Errorf("unable to publish user created: %w", err)
	}
	return user.UserID, nil
}
