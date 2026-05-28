package services

import (
	"context"
	"errors"
	"todo-sap-onboarding/internal/models"
	"todo-sap-onboarding/internal/repository"
)

type tasklistRepository interface {
	repository.Repository[models.TaskListDto, models.TaskList]
	AddUserToList(ctx context.Context, listId, userId string) error
	RemoveUserFromList(ctx context.Context, listID, userID string) error
	GetListUsers(ctx context.Context, listId string) ([]models.User, error)
}

type TaskListService struct {
	listRepo tasklistRepository
}

func NewTaskListService(lr tasklistRepository) *TaskListService {
	return &TaskListService{
		listRepo: lr,
	}
}

func (s *TaskListService) CreateList(ctx context.Context, name, description, ownerID string) (*models.TaskList, error) {
	taskListDto := models.NewTaskListDto(name, description, ownerID)
	if taskListDto == nil {
		return nil, errors.New("could not create task list dto: invalid input")
	}
	return s.listRepo.Create(ctx, *taskListDto)
}

func (s *TaskListService) GetList(ctx context.Context, listID string) (*models.TaskList, error) {
	if listID == "" {
		return nil, errors.New("cannot fetch task list based on empty ID")
	}
	return s.listRepo.FetchByID(ctx, listID)
}

func (s *TaskListService) GetLists(ctx context.Context) ([]models.TaskList, error) {
	return s.listRepo.FetchAll(ctx)
}

func (s *TaskListService) DeleteList(ctx context.Context, listID string) (string, error) {
	if listID == "" {
		return "", errors.New("could not delete task list based on empty ID")
	}
	return s.listRepo.Delete(ctx, listID)
}

func (s *TaskListService) AddMember(ctx context.Context, listID, userId string) error {
	if listID == "" {
		return errors.New("cannot add user to task list with empty listId")
	}
	if userId == "" {
		return errors.New("cannot add user with empty userId to task list")
	}
	return s.listRepo.AddUserToList(ctx, listID, userId)
}

func (s *TaskListService) RemoveMember(ctx context.Context, listID, userId string) error {
	if listID == "" {
		return errors.New("cannot remove user from task list with empty listId")
	}
	if userId == "" {
		return errors.New("cannot remove user with empty userId from task list")
	}
	return s.listRepo.RemoveUserFromList(ctx, listID, userId)
}

func (s *TaskListService) GetListUsers(ctx context.Context, listId string) ([]models.User, error) {
	if listId == "" {
		return nil, errors.New("could not get list users: empty list ID")
	}
	return s.listRepo.GetListUsers(ctx, listId)
}

func (s *TaskListService) RemoveUserFromList(ctx context.Context, listID, userID string) error {
	if listID == "" {
		return errors.New("cannot remove user from task list with empty listId")
	}
	if userID == "" {
		return errors.New("cannot remove user with empty userId from task list")
	}
	return s.listRepo.RemoveUserFromList(ctx, listID, userID)
}
