package services

import (
	"context"
	"errors"
	"todo-sap-onboarding/internal/models"
	"todo-sap-onboarding/internal/repository"
)

type TasklistRepository interface {
	repository.Repository[models.TaskListDto, models.TaskList]
	FetchByOwner(ctx context.Context, ownerID string) ([]*models.TaskList, error)
	IsUserOwnerOfListByEmail(ctx context.Context, listID, userEmail string) (bool, error)
}

type TaskListService interface {
	CreateList(ctx context.Context, name, description, ownerID string) (*models.TaskList, error)
	GetList(ctx context.Context, listID string) (*models.TaskList, error)
	GetLists(ctx context.Context) ([]*models.TaskList, error)
	GetListsBulkedByIDs(ctx context.Context, listIDs []string) ([]*models.TaskList, error)
	DeleteList(ctx context.Context, listID string) (string, error)
	IsUserOwner(ctx context.Context, listID, userEmail string) (bool, error)
}

type TaskListServiceImpl struct {
	listRepo TasklistRepository
}

func NewTaskListService(lr TasklistRepository) *TaskListServiceImpl {
	return &TaskListServiceImpl{
		listRepo: lr,
	}
}

func (s *TaskListServiceImpl) CreateList(ctx context.Context, name, description, ownerID string) (*models.TaskList, error) {
	taskListDto := models.NewTaskListDto(name, description, ownerID)
	if taskListDto == nil {
		return nil, errors.New("could not create task list dto: invalid input")
	}
	return s.listRepo.Create(ctx, *taskListDto)
}

func (s *TaskListServiceImpl) GetList(ctx context.Context, listID string) (*models.TaskList, error) {
	if listID == "" {
		return nil, errors.New("cannot fetch task list based on empty ID")
	}
	return s.listRepo.FetchByID(ctx, listID)
}

func (s *TaskListServiceImpl) GetLists(ctx context.Context) ([]*models.TaskList, error) {
	return s.listRepo.FetchAll(ctx)
}

func (s *TaskListServiceImpl) GetListsBulkedByIDs(ctx context.Context, listIDs []string) ([]*models.TaskList, error) {
	if len(listIDs) == 0 {
		return []*models.TaskList{}, nil
	}
	return s.listRepo.FetchByIDsBulk(ctx, listIDs)
}

func (s *TaskListServiceImpl) DeleteList(ctx context.Context, listID string) (string, error) {
	if listID == "" {
		return "", errors.New("could not delete task list based on empty ID")
	}
	return s.listRepo.Delete(ctx, listID)
}

func (s *TaskListServiceImpl) IsUserOwner(ctx context.Context, listID, userEmail string) (bool, error) {
	if listID == "" {
		return false, errors.New("cannot check task list ownership based on empty list ID")
	}
	if userEmail == "" {
		return false, errors.New("cannot check task list ownership based on empty user email")
	}
	return s.listRepo.IsUserOwnerOfListByEmail(ctx, listID, userEmail)
}
