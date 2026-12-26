// Package fake holds in-memory implementations of the ports, for the tests of the use cases.
package fake

import (
	"context"
	"sync"

	"github.com/Victor118/ads-kafka/users/internal/cmd/users-api/domain"
	"github.com/Victor118/ads-kafka/users/internal/cmd/users-api/usecase/ports"
)

// Fails to compile if UserRepo no longer satisfies the port.
var _ ports.Users = (*UserRepo)(nil)

// UserRepo stores users in memory.
type UserRepo struct {
	mu    sync.Mutex
	users map[string]domain.User
}

// NewFakeUserRepo returns an empty repository.
func NewFakeUserRepo() *UserRepo {
	return &UserRepo{users: make(map[string]domain.User)}
}

// CreateUser stores the user under the id it carries.
func (r *UserRepo) CreateUser(_ context.Context, user domain.User) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.users[user.UserID] = user

	return nil
}

// FindByID returns a stored user, or domain.ErrUserNotFound. It is not part of the port: the tests use it to check what the
// use case stored.
func (r *UserRepo) FindByID(_ context.Context, id string) (domain.User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	user, ok := r.users[id]
	if !ok {
		return domain.User{}, domain.ErrUserNotFound
	}

	return user, nil
}
