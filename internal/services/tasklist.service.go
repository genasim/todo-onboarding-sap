package services

import (
	"context"
	"errors"
	"todo-sap-onboarding/internal/models"
	"todo-sap-onboarding/internal/repository"
)

type TasklistRepository interface {
	repository.Repository[models.TaskListDto, models.TaskList]
	AddUserToList(ctx context.Context, listId, userId string) error
	RemoveUserFromList(ctx context.Context, listID, userID string) error
	GetListUsers(ctx context.Context, listId string) ([]models.User, error)
}

type TaskListService interface {
	CreateList(ctx context.Context, name, description, ownerID string) (*models.TaskList, error)
	GetList(ctx context.Context, listID string) (*models.TaskList, error)
	GetLists(ctx context.Context) ([]models.TaskList, error)
	DeleteList(ctx context.Context, listID string) (string, error)
	AddMember(ctx context.Context, listID, userId string) error
	RemoveMember(ctx context.Context, listID, userId string) error
	GetListMembers(ctx context.Context, listId string) ([]models.User, error)
}

type taskListService struct {
	listRepo TasklistRepository
}

func NewTaskListService(lr TasklistRepository) TaskListService {
	return &taskListService{
		listRepo: lr,
	}
}

func (s *taskListService) CreateList(ctx context.Context, name, description, ownerID string) (*models.TaskList, error) {
	taskListDto := models.NewTaskListDto(name, description, ownerID)
	if taskListDto == nil {
		return nil, errors.New("could not create task list dto: invalid input")
	}
	return s.listRepo.Create(ctx, *taskListDto)
}

func (s *taskListService) GetList(ctx context.Context, listID string) (*models.TaskList, error) {
	if listID == "" {
		return nil, errors.New("cannot fetch task list based on empty ID")
	}
	return s.listRepo.FetchByID(ctx, listID)
}

func (s *taskListService) GetLists(ctx context.Context) ([]models.TaskList, error) {
	return s.listRepo.FetchAll(ctx)
}

func (s *taskListService) DeleteList(ctx context.Context, listID string) (string, error) {
	if listID == "" {
		return "", errors.New("could not delete task list based on empty ID")
	}
	return s.listRepo.Delete(ctx, listID)
}

func (s *taskListService) AddMember(ctx context.Context, listID, userId string) error {
	if listID == "" {
		return errors.New("cannot add user to task list with empty listId")
	}
	if userId == "" {
		return errors.New("cannot add user with empty userId to task list")
	}
	return s.listRepo.AddUserToList(ctx, listID, userId)
}

func (s *taskListService) RemoveMember(ctx context.Context, listID, userId string) error {
	if listID == "" {
		return errors.New("cannot remove user from task list with empty listId")
	}
	if userId == "" {
		return errors.New("cannot remove user with empty userId from task list")
	}
	return s.listRepo.RemoveUserFromList(ctx, listID, userId)
}

func (s *taskListService) GetListMembers(ctx context.Context, listId string) ([]models.User, error) {
	if listId == "" {
		return nil, errors.New("could not get list users: empty list ID")
	}
	return s.listRepo.GetListUsers(ctx, listId)
}
