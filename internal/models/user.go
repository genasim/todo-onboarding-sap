package models

import (
	"strings"

	"github.com/google/uuid"
)

type User struct {
	ID       string `json:"id"`
	Email    string `json:"email"`
	GitHubID int64  `json:"github_id"`
	Username string `json:"username"`
	IsAdmin  bool   `json:"is_admin"`
}

func New(username, email, password string, isAdmin bool) *User {
	if strings.Compare(username, "") == 0 {
		return nil
	}

	if strings.Compare(password, "") == 0 {
		return nil
	}

	if strings.Compare(email, "") == 0 {
		return nil
	}

	return &User{
		ID:       uuid.New().String(),
		Email:    email,
		IsAdmin:  isAdmin,
		Username: username,
	}
}
