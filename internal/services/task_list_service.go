package services

import (
	"context"
	"errors"
	"todo-sap-onboarding/internal/models"
)

type taskListRepository interface {
	Create(ctx context.Context, list models.TaskListDto) (models.TaskList, error)
	GetByID(ctx context.Context, id string) (models.TaskList, error)
	Update(ctx context.Context, list models.TaskList) error
}

type TaskListService struct {
	listRepo taskListRepository
}

func NewTaskListService(lr taskListRepository) *TaskListService {
	return &TaskListService{
		listRepo: lr,
	}
}

func (s *TaskListService) CreateList(ctx context.Context, name, ownerEmail string) (models.TaskList, error) {
	taskListDto := models.TaskListDto{
		Name:         name,
		OwnerEmail:   ownerEmail,
		MemberEmails: nil,
	}
	return s.listRepo.Create(ctx, taskListDto)
}

func (s *TaskListService) AddMember(ctx context.Context, listID, requesterEmail, newMemberEmail string) (newMember string, err error) {
	if listID == "" {
		return "", errors.New("cannot fetch task list based on empty ID")
	}
	return "", nil
}

func (s *TaskListService) GetList(ctx context.Context, listID string) (models.TaskList, error) {
	if listID == "" {
		return models.TaskList{}, errors.New("cannot fetch task list based on empty ID")
	}
	return s.listRepo.GetByID(ctx, listID)
}
