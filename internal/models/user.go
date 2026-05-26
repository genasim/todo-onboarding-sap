package models

type UserDto struct {
	Email    string `json:"email"`
	Name     string `json:"name"`
	GithubID int64  `json:"github_id"`
}

type User struct {
	UserDto
	ID string `json:"id"`
}

func NewDto(email, name string, githubID int64) *UserDto {
	if name == "" {
		return nil
	}

	if email == "" {
		return nil
	}

	if githubID < 0 {
		return nil
	}

	return &UserDto{
		Email:    email,
		Name:     name,
		GithubID: githubID,
	}
}
