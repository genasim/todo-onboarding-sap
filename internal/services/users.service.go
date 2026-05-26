package services

import (
	"context"
	"errors"
	"todo-sap-onboarding/internal/models"
	"todo-sap-onboarding/internal/repository"
)

type UserService struct {
	repo repository.Repository[models.UserDto, models.User]
}

func NewUserService(repo repository.Repository[models.UserDto, models.User]) *UserService {
	return &UserService{
		repo: repo,
	}
}

func (s *UserService) CreateUser(ctx context.Context, name, email string) (*models.User, error) {
	dto := models.NewUserDto(name, email)
	if dto == nil {
		return nil, errors.New("could not create user dto: invalid input")
	}
	return s.repo.Create(ctx, *dto)
}

func (s *UserService) GetUser(ctx context.Context, userId string) (*models.User, error) {
	if userId == "" {
		return nil, errors.New("cannot fetch task list based on empty ID")
	}
	return s.repo.FetchByID(ctx, userId)
}

func (s *UserService) GetUsers(ctx context.Context) ([]models.User, error) {
	return s.repo.FetchAll(ctx)
}

func (s *UserService) UpdateUser(ctx context.Context, user models.User) error {
	return s.repo.Update(ctx, &user)
}

func (s *UserService) DeleteUser(ctx context.Context, userId string) (string, error) {
	if userId == "" {
		return "", errors.New("cannot delete user based on empty ID")
	}
	return s.repo.Delete(ctx, userId)
}
