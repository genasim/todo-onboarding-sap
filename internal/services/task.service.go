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

type TaskService struct {
	taskRepo TaskRepository
}

func NewTaskService(taskRepo TaskRepository) *TaskService {
	return &TaskService{
		taskRepo: taskRepo,
	}
}

func (s *TaskService) CreateTask(ctx context.Context, title, listId, creatorId, description string) (*models.Task, error) {
	dto := models.NewTaskDto(listId, creatorId, title, description, false)
	if dto == nil {
		return nil, errors.New("could not create task dto: invalid input")
	}
	return s.taskRepo.Create(ctx, *dto)
}

func (s *TaskService) GetTask(ctx context.Context, id string) (*models.Task, error) {
	if id == "" {
		return nil, errors.New("cannot fetch task based on empty ID")
	}
	return s.taskRepo.FetchByID(ctx, id)
}

func (s *TaskService) UpdateTask(ctx context.Context, task *models.Task) error {
	if task == nil {
		return errors.New("could not update task: nil pointer")
	}
	return s.taskRepo.Update(ctx, task)
}

func (s *TaskService) DeleteTask(ctx context.Context, id string) (string, error) {
	if id == "" {
		return "", errors.New("could not delete task based on empty ID")
	}
	return s.taskRepo.Delete(ctx, id)
}

func (s *TaskService) GetTasks(ctx context.Context) ([]models.Task, error) {
	return s.taskRepo.FetchAll(ctx)
}

func (s *TaskService) GetTasksForList(ctx context.Context, listId string) ([]models.Task, error) {
	if listId == "" {
		return nil, errors.New("could not get tasks for list: empty list ID")
	}
	return s.taskRepo.FetchAllTasksForList(ctx, listId)
}

func (s *TaskService) GetTasksForUser(ctx context.Context, userId string) ([]models.Task, error) {
	if userId == "" {
		return nil, errors.New("could not get tasks for user: empty user ID")
	}
	return s.taskRepo.FetchAllTasksForUser(ctx, userId)
}
