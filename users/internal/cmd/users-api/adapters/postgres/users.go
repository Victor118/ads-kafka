// Package postgres holds the PostgreSQL implementations of the ports.
package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/Victor118/ads-kafka/users/internal/cmd/users-api/domain"
	"github.com/Victor118/ads-kafka/users/internal/cmd/users-api/usecase/ports"
)

// Fails to compile if UserRepo no longer satisfies the port.
var _ ports.Users = (*UserRepo)(nil)

// executor is the part of *sql.DB and *sql.Tx the repository needs: it works inside a transaction or without one.
type executor interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// UserRepo stores users in the users schema.
type UserRepo struct {
	db executor
}

// NewUserRepo returns a repository running its queries on db, a *sql.DB or a *sql.Tx.
func NewUserRepo(db executor) *UserRepo {
	return &UserRepo{db: db}
}

// CreateUser inserts the user under the id it carries.
func (r *UserRepo) CreateUser(ctx context.Context, user domain.User) error {
	const query = `INSERT INTO users.users (id, nickname) VALUES ($1, $2)`

	if _, err := r.db.ExecContext(ctx, query, user.UserID, user.Nickname); err != nil {
		return fmt.Errorf("unable to insert user: %w", err)
	}

	return nil
}

// FindByID returns a stored user, or domain.ErrUserNotFound.
func (r *UserRepo) FindByID(ctx context.Context, id string) (domain.User, error) {
	const query = `SELECT id::text, nickname FROM users.users WHERE id = $1`

	var user domain.User

	err := r.db.QueryRowContext(ctx, query, id).Scan(&user.UserID, &user.Nickname)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.User{}, domain.ErrUserNotFound
	}

	if err != nil {
		return domain.User{}, fmt.Errorf("unable to find user: %w", err)
	}

	return user, nil
}
