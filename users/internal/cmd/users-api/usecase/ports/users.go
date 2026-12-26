package ports

import (
	"context"

	"github.com/Victor118/ads-kafka/users/internal/cmd/users-api/domain"
)

type Users interface {
	CreateUser(ctx context.Context, user domain.User) error
}
