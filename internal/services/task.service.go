package services

import (
	"context"
	"errors"
	"todo-sap-onboarding/internal/models"
	"todo-sap-onboarding/internal/repository"
)

type TaskRepository interface {
	repository.Repository[models.TaskDto, models.Task]
	FetchAllTasksForList(ctx context.Context, listId string) ([]models.Task, error)
	FetchAllTasksForUser(ctx context.Context, userId string) ([]models.Task, error)
}

type TaskService interface {
	CreateTask(ctx context.Context, title, listId, creatorId, description string) (*models.Task, error)
	GetTask(ctx context.Context, id string) (*models.Task, error)
	UpdateTask(ctx context.Context, task *models.Task) error
	DeleteTask(ctx context.Context, id string) (string, error)
	GetTasks(ctx context.Context) ([]models.Task, error)
	GetTasksForList(ctx context.Context, listId string) ([]models.Task, error)
	GetTasksForUser(ctx context.Context, userId string) ([]models.Task, error)
}

type taskService struct {
	taskRepo TaskRepository
}

func NewTaskService(taskRepo TaskRepository) TaskService {
	return &taskService{
		taskRepo: taskRepo,
	}
}

func (s *taskService) CreateTask(ctx context.Context, title, listId, creatorId, description string) (*models.Task, error) {
	dto := models.NewTaskDto(listId, creatorId, title, description, false)
	if dto == nil {
		return nil, errors.New("could not create task dto: invalid input")
	}
	return s.taskRepo.Create(ctx, *dto)
}

func (s *taskService) GetTask(ctx context.Context, id string) (*models.Task, error) {
	if id == "" {
		return nil, errors.New("cannot fetch task based on empty ID")
	}
	return s.taskRepo.FetchByID(ctx, id)
}

func (s *taskService) UpdateTask(ctx context.Context, task *models.Task) error {
	if task == nil {
		return errors.New("could not update task: nil pointer")
	}
	return s.taskRepo.Update(ctx, task)
}

func (s *taskService) DeleteTask(ctx context.Context, id string) (string, error) {
	if id == "" {
		return "", errors.New("could not delete task based on empty ID")
	}
	return s.taskRepo.Delete(ctx, id)
}

func (s *taskService) GetTasks(ctx context.Context) ([]models.Task, error) {
	return s.taskRepo.FetchAll(ctx)
}

func (s *taskService) GetTasksForList(ctx context.Context, listId string) ([]models.Task, error) {
	if listId == "" {
		return nil, errors.New("could not get tasks for list: empty list ID")
	}
	return s.taskRepo.FetchAllTasksForList(ctx, listId)
}

func (s *taskService) GetTasksForUser(ctx context.Context, userId string) ([]models.Task, error) {
	if userId == "" {
		return nil, errors.New("could not get tasks for user: empty user ID")
	}
	return s.taskRepo.FetchAllTasksForUser(ctx, userId)
}
