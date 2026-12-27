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
	err          error
}

// NewEventPublisher returns a publisher that has not published anything yet.
func NewEventPublisher() *EventPublisher {
	return &EventPublisher{}
}

func (e *EventPublisher) FailWith(err error) {
	e.err = err
}

func (e *EventPublisher) PublishUserCreated(ctx context.Context, event domain.UserCreated) error {
	if e.err != nil {
		return e.err
	}
	e.UsersCreated = append(e.UsersCreated, event)
	return nil
}
