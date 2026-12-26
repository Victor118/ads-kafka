package usecase_test

import (
	"testing"
)

func TestCreateUser(t *testing.T) {
	scenario := givenNoUsers(t)
	const nickname = "Michel"
	scenario.whenCreateUser(nickname)
	scenario.thenUserIsCreated(nickname)

}
