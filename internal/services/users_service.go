package services

import (
	"context"
	"errors"
	"todo-sap-onboarding/internal/models"
)

type userRepository interface {
	GetByEmail(ctx context.Context, email string) (models.User, error)
	Create(ctx context.Context, user models.User) error
}

type UserService struct {
	repo        userRepository
	requiredOrg string
}

func NewUserService(repo userRepository, org string) *UserService {
	return &UserService{
		repo:        repo,
		requiredOrg: org,
	}
}

func (s *UserService) SyncGitHubUser(ctx context.Context, email string, userOrgs []string) (models.User, error) {
	authorized := false
	for _, o := range userOrgs {
		if o == s.requiredOrg {
			authorized = true
			break
		}
	}

	if !authorized {
		return models.User{}, errors.New("unauthorized: not a member of the required GitHub organization")
	}

	user, err := s.repo.GetByEmail(ctx, email)
	if err != nil {
		user = models.User{
			Email:   email,
			IsAdmin: false,
		}
		if err := s.repo.Create(ctx, user); err != nil {
			return models.User{}, err
		}
	}

	return user, nil
}
