package models

import "todo-sap-onboarding/internal/graph/model"

type UserDto struct {
	Email string `json:"email"`
	Name  string `json:"name"`
}

type User struct {
	Email string `json:"email"`
	Name  string `json:"name"`
	ID    string `json:"id"`
}

func (u User) GetID() string {
	return u.ID
}

func NewUserDto(name, email string) *UserDto {
	if name == "" {
		return nil
	}

	if email == "" {
		return nil
	}

	return &UserDto{
		Name:  name,
		Email: email,
	}
}

func UserToGraphql(user *User) model.User {
	return model.User{
		ID:    user.ID,
		Email: user.Email,
		Name:  user.Name,
	}
}
