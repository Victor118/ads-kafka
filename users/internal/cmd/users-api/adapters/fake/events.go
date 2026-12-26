package fake

import (
	"context"

	"github.com/Victor118/ads-kafka/users/internal/cmd/users-api/domain"
	"github.com/Victor118/ads-kafka/users/internal/cmd/users-api/usecase/ports"
)

var _ ports.EventPublisher = (*EventPublisher)(nil)

// EventPublisher records the published events in memory.
type EventPublisher struct {
	UsersCreated []domain.UserCreated
}

// NewEventPublisher returns a publisher that has not published anything yet.
func NewEventPublisher() *EventPublisher {
	return &EventPublisher{}
}

func (e *EventPublisher) PublishUserCreated(ctx context.Context, event domain.UserCreated) error {
	e.UsersCreated = append(e.UsersCreated, event)
	return nil
}
