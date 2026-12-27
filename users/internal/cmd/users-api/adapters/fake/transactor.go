package fake

import (
	"context"
	"maps"
	"slices"

	"github.com/Victor118/ads-kafka/users/internal/cmd/users-api/usecase/ports"
)

var _ ports.Transactor = (*Transactor)(nil)

type Transactor struct {
	users  *UserRepo
	events *EventPublisher
}

// NewTransactor returns a transactor covering the given fakes.
func NewTransactor(users *UserRepo, events *EventPublisher) *Transactor {
	return &Transactor{users: users, events: events}
}

// WithinTx runs fn, and puts the fakes back in their previous state when it fails.
func (t *Transactor) WithinTx(_ context.Context, fn func(users ports.Users, events ports.EventPublisher) error) error {
	storedUsers, publishedEvents := maps.Clone(t.users.users), slices.Clone(t.events.UsersCreated)

	if err := fn(t.users, t.events); err != nil {
		t.users.users, t.events.UsersCreated = storedUsers, publishedEvents

		return err
	}

	return nil
}
