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
		transactor ports.Transactor
	}
)

func NewCreateUserFunc(transactor ports.Transactor) CreateUserFunc {
	return createUser{transactor: transactor}.createUser
}

func (c createUser) createUser(ctx context.Context, request CreateUserRequest) (string, error) {
	user, err := domain.NewUser(uuid.NewString(), request.Nickname)
	if err != nil {
		return "", err
	}

	err = c.transactor.WithinTx(ctx, func(users ports.Users, events ports.EventPublisher) error {
		if err := users.CreateUser(ctx, user); err != nil {
			return fmt.Errorf("unable to create user: %w", err)
		}
		event := domain.UserCreated{UserID: user.UserID, Nickname: user.Nickname}
		if err := events.PublishUserCreated(ctx, event); err != nil {
			return fmt.Errorf("unable to publish user created: %w", err)
		}
		return nil
	})

	if err != nil {
		return "", err
	}

	return user.UserID, nil
}
