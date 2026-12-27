package domain

import (
	"fmt"
	"strings"
)

type User struct {
	UserID   string `json:"user_id"`
	Nickname string `json:"nickname"`
}

func NewUser(id, nickname string) (User, error) {
	nickname = strings.TrimSpace(nickname)
	if nickname == "" {
		return User{}, fmt.Errorf("%w: nickname is empty", ErrInvalidUser)
	}
	return User{UserID: id, Nickname: nickname}, nil
}
