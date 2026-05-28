package models

type UserDto struct {
	Email string `json:"email"`
	Name  string `json:"name"`
}

type User struct {
	UserDto
	ID string `json:"id"`
}

func NewUserDto(email, name string) *UserDto {
	if name == "" {
		return nil
	}

	if email == "" {
		return nil
	}

	return &UserDto{
		Email: email,
		Name:  name,
	}
}
