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

func TestCreateUserEmptyNicknameFail(t *testing.T) {
	s := givenNoUsers(t)
	s.whenCreateUser("")
	s.thenUserWithoutNicknameRefused()
	s.thenNoEventIsPublished()
}

func TestCreateUserBlankNicknameFail(t *testing.T) {
	s := givenNoUsers(t)
	s.whenCreateUser("     ")
	s.thenUserWithoutNicknameRefused()
	s.thenNoEventIsPublished()
}

func TestCreateUserPublicationFail(t *testing.T) {
	s := givenNoUsers(t)
	s.givenEventPublicationFail()

	s.whenCreateUser("Michel")

	s.thenCreationFails()
	s.thenNoUserIsStored()
	s.thenNoEventIsPublished()
}
