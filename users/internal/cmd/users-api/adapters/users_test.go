package adapters_test

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/stretchr/testify/require"

	"github.com/Victor118/ads-kafka/users/internal/cmd/users-api/adapters/fake"
	"github.com/Victor118/ads-kafka/users/internal/cmd/users-api/adapters/postgres"
	"github.com/Victor118/ads-kafka/users/internal/cmd/users-api/domain"
	"github.com/Victor118/ads-kafka/users/internal/cmd/users-api/usecase/ports"
)

// defaultDSN reaches the database of the stack from the devcontainer, with the role of the users service.
const defaultDSN = "postgres://users:users@ads-database:5432/ads?sslmode=disable"

// users is what the contract needs from an implementation: the port, and a way to read back what it stored.
type users interface {
	ports.Users
	FindByID(ctx context.Context, id string) (domain.User, error)
}

// TestUsersContract runs the same tests on every implementation of ports.Users, so that the fake the use cases are tested
// with behaves like the real database.
func TestUsersContract(t *testing.T) {
	implementations := map[string]func(t *testing.T) users{
		"fake":     func(*testing.T) users { return fake.NewFakeUserRepo() },
		"postgres": func(t *testing.T) users { return postgres.NewUserRepo(beginTx(t)) },
	}

	for name, newRepo := range implementations {
		t.Run(name, func(t *testing.T) {
			t.Run("stores the user", func(t *testing.T) {
				repo := newRepo(t)
				user := domain.User{UserID: uuid.NewString(), Nickname: "Michel"}

				require.NoError(t, repo.CreateUser(t.Context(), user))

				stored, err := repo.FindByID(t.Context(), user.UserID)
				require.NoError(t, err)
				require.Equal(t, user, stored)
			})

			t.Run("refuses a duplicate id", func(t *testing.T) {
				repo := newRepo(t)
				id := uuid.NewString()
				require.NoError(t, repo.CreateUser(t.Context(), domain.User{UserID: id, Nickname: "Michel"}))

				err := repo.CreateUser(t.Context(), domain.User{UserID: id, Nickname: "Jacques"})

				require.Error(t, err)
			})

			t.Run("does not find an unknown user", func(t *testing.T) {
				repo := newRepo(t)

				_, err := repo.FindByID(t.Context(), uuid.NewString())

				require.ErrorIs(t, err, domain.ErrUserNotFound)
			})
		})
	}
}

// beginTx opens a transaction on the real database, rolled back at the end of the test so that it leaves no data. The
// test is skipped when the database is unreachable, but fails when it answers with an error, such as a wrong password.
func beginTx(t *testing.T) *sql.Tx {
	t.Helper()

	dsn := os.Getenv("USERS_DATABASE_URL")
	if dsn == "" {
		dsn = defaultDSN
	}

	db, err := sql.Open("pgx", dsn)
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			require.NoError(t, err)
		}
		t.Skipf("database unreachable: %v", err)
	}

	// Not t.Context(): it is cancelled before the cleanups run.
	tx, err := db.BeginTx(context.Background(), nil)
	require.NoError(t, err)
	t.Cleanup(func() { _ = tx.Rollback() })

	return tx
}
