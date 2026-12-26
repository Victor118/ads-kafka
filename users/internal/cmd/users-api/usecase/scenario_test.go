package usecase_test

import (
	"context"
	"testing"

	"github.com/Victor118/ads-kafka/users/internal/cmd/users-api/adapters/fake"
	"github.com/Victor118/ads-kafka/users/internal/cmd/users-api/domain"
	"github.com/Victor118/ads-kafka/users/internal/cmd/users-api/usecase"
	"github.com/stretchr/testify/require"
)

type scenario struct {
	t     *testing.T
	ctx   context.Context
	users *fake.UserRepo

	userID string
	err    error
}

func givenNoUsers(t *testing.T) *scenario {
	t.Helper()

	return &scenario{
		t:     t,
		ctx:   t.Context(),
		users: fake.NewFakeUserRepo(),
	}
}

func (s *scenario) whenCreateUser(nickname string) {
	s.t.Helper()

	request := usecase.CreateUserRequest{
		Nickname: nickname,
	}
	s.userID, s.err = usecase.NewCreateUserFunc(s.users)(s.ctx, request)

}

func (s *scenario) thenUserIsCreated(nickname string) {
	s.t.Helper()

	require.NoError(s.t, s.err)

	user, err := s.users.FindByID(s.ctx, s.userID)
	require.NoError(s.t, err)
	require.Equal(s.t, domain.User{UserID: s.userID, Nickname: nickname}, user)

}
