package services

import (
	"context"
	"errors"
	"todo-sap-onboarding/internal/models"
	"todo-sap-onboarding/internal/repository"
)

type UserService interface {
	CreateUser(ctx context.Context, name, email string) (*models.User, error)
	GetUser(ctx context.Context, userId string) (*models.User, error)
	GetUsers(ctx context.Context) ([]*models.User, error)
	GetUsersByIDs(ctx context.Context, userIDs []string) ([]*models.User, error)
	UpdateUser(ctx context.Context, user models.User) error
	DeleteUser(ctx context.Context, userId string) (string, error)
	GetUserByEmail(ctx context.Context, email string) (*models.User, error)
}

type UserRepository interface {
	repository.Repository[models.UserDto, models.User]
	FetchUserByEmail(ctx context.Context, email string) (*models.User, error)
}

type UserServiceImpl struct {
	repo UserRepository
}

func NewUserService(repo UserRepository) *UserServiceImpl {
	return &UserServiceImpl{
		repo: repo,
	}
}

func (s *UserServiceImpl) CreateUser(ctx context.Context, name, email string) (*models.User, error) {
	dto := models.NewUserDto(name, email)
	if dto == nil {
		return nil, errors.New("could not create user dto: invalid input")
	}
	return s.repo.Create(ctx, *dto)
}

func (s *UserServiceImpl) GetUser(ctx context.Context, userId string) (*models.User, error) {
	if userId == "" {
		return nil, errors.New("cannot fetch task list based on empty ID")
	}
	return s.repo.FetchByID(ctx, userId)
}

func (s *UserServiceImpl) GetUserByEmail(ctx context.Context, email string) (*models.User, error) {
	if email == "" {
		return nil, errors.New("cannot fetch task list based on empty email")
	}
	return s.repo.FetchUserByEmail(ctx, email)
}

func (s *UserServiceImpl) GetUsers(ctx context.Context) ([]*models.User, error) {
	return s.repo.FetchAll(ctx)
}

func (s *UserServiceImpl) GetUsersByIDs(ctx context.Context, userIDs []string) ([]*models.User, error) {
	if len(userIDs) == 0 {
		return []*models.User{}, nil
	}
	return s.repo.FetchByIDsBulk(ctx, userIDs)
}

func (s *UserServiceImpl) UpdateUser(ctx context.Context, user models.User) error {
	return s.repo.Update(ctx, &user)
}

func (s *UserServiceImpl) DeleteUser(ctx context.Context, userId string) (string, error) {
	if userId == "" {
		return "", errors.New("cannot delete user based on empty ID")
	}
	return s.repo.Delete(ctx, userId)
}
