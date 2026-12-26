package usecase_test

import (
	"testing"
)

func TestCreateUser(t *testing.T) {
	s := givenNoUsers(t)
	const nickname = "Michel"
	s.whenCreateUser(nickname)
	s.thenUserIsCreated(nickname)
	s.thenUserCreatedIsPublished(nickname)
}
