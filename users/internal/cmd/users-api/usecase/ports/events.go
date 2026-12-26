package ports

import (
	"context"

	"github.com/Victor118/ads-kafka/users/internal/cmd/users-api/domain"
)

// EventPublisher announces what happened to the users to the other services.
type EventPublisher interface {
	// PublishUserCreated announces that a user has been created. It must be called once the user is stored.
	PublishUserCreated(ctx context.Context, event domain.UserCreated) error
}
