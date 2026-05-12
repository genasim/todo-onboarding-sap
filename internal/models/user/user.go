package user

import (
	"strings"
	"time"
)

type User struct {
	id        int
	username  string
	email     string
	password  string
	createdAt int64 // timestamp
}

var _id = 0

func New(username, email, password string) *User {
	if strings.Compare(username, "") == 0 {
		return nil
	}

	if strings.Compare(password, "") == 0 {
		return nil
	}

	if strings.Compare(email, "") == 0 {
		return nil
	}

	_id++
	return &User{
		id:        _id,
		username:  username,
		email:     email,
		password:  password,
		createdAt: time.Now().Unix(),
	}
}
