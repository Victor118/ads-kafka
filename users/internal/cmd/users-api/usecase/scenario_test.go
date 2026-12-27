package usecase_test

import (
	"context"
	"errors"
	"testing"

	"github.com/Victor118/ads-kafka/users/internal/cmd/users-api/adapters/fake"
	"github.com/Victor118/ads-kafka/users/internal/cmd/users-api/domain"
	"github.com/Victor118/ads-kafka/users/internal/cmd/users-api/usecase"
	"github.com/stretchr/testify/require"
)

type scenario struct {
	t              *testing.T
	ctx            context.Context
	users          *fake.UserRepo
	eventPublisher *fake.EventPublisher

	userID string
	err    error
}

func givenNoUsers(t *testing.T) *scenario {
	t.Helper()

	return &scenario{
		t:              t,
		ctx:            t.Context(),
		users:          fake.NewFakeUserRepo(),
		eventPublisher: fake.NewEventPublisher(),
	}
}

func (s *scenario) whenCreateUser(nickname string) {
	s.t.Helper()

	request := usecase.CreateUserRequest{
		Nickname: nickname,
	}
	fakeTransactor := fake.NewTransactor(s.users, s.eventPublisher)
	s.userID, s.err = usecase.NewCreateUserFunc(fakeTransactor)(s.ctx, request)
}

func (s *scenario) thenUserIsCreated(nickname string) {
	s.t.Helper()

	require.NoError(s.t, s.err)

	user, err := s.users.FindByID(s.ctx, s.userID)
	require.NoError(s.t, err)
	require.Equal(s.t, domain.User{UserID: s.userID, Nickname: nickname}, user)
}

func (s *scenario) thenUserCreatedIsPublished(nickname string) {
	s.t.Helper()

	expected := []domain.UserCreated{{UserID: s.userID, Nickname: nickname}}
	require.Equal(s.t, expected, s.eventPublisher.UsersCreated)
}

func (s *scenario) thenUserWithoutNicknameRefused() {
	s.t.Helper()

	require.ErrorIs(s.t, s.err, domain.ErrInvalidUser)
}

func (s *scenario) thenNoEventIsPublished() {
	s.t.Helper()

	require.Empty(s.t, s.eventPublisher.UsersCreated)
}

func (s *scenario) givenEventPublicationFail() {
	s.t.Helper()

	s.eventPublisher.FailWith(errors.New("publication failed"))
}

func (s *scenario) thenCreationFails() {
	s.t.Helper()

	require.Error(s.t, s.err)
}

func (s *scenario) thenNoUserIsStored() {
	s.t.Helper()

	require.Zero(s.t, s.users.Count())
}
