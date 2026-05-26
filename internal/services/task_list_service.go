package services

import (
	"context"
	"errors"
	"todo-sap-onboarding/internal/models"
	"todo-sap-onboarding/internal/repository"
)

type TaskListService struct {
	listRepo repository.Repository[models.TaskListDto, models.TaskList]
}

func NewTaskListService(lr repository.Repository[models.TaskListDto, models.TaskList]) *TaskListService {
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

func (s *TaskListService) AddMember(ctx context.Context, listID, requesterEmail, newMemberEmail string) (newMember string, err error) {
	if listID == "" {
		return "", errors.New("cannot fetch task list based on empty ID")
	}
	return "", nil
}

func (s *TaskListService) GetList(ctx context.Context, listID string) (*models.TaskList, error) {
	if listID == "" {
		return &models.TaskList{}, errors.New("cannot fetch task list based on empty ID")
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
