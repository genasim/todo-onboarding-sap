package services

import (
	"context"
	"errors"
	"todo-sap-onboarding/internal/models"
	"todo-sap-onboarding/internal/repository"
)

type TaskRepository interface {
	repository.Repository[models.TaskDto, models.Task]
	FetchTasksGroupedByListId(ctx context.Context, listIDs []string) (map[string][]*models.Task, error)
	FetchTasksGroupedByCreatorId(ctx context.Context, userIDs []string) (map[string][]*models.Task, error)
}

type TaskService interface {
	CreateTask(ctx context.Context, title, listId, creatorId, description string) (*models.Task, error)
	GetTask(ctx context.Context, id string) (*models.Task, error)
	GetTasksBulkedByIDs(ctx context.Context, taskIDs []string) ([]*models.Task, error)
	UpdateTask(ctx context.Context, task *models.Task) error
	DeleteTask(ctx context.Context, id string) (string, error)
	GetTasks(ctx context.Context) ([]*models.Task, error)
	GetTasksForList(ctx context.Context, listId string) ([]*models.Task, error)
	GetTasksByUser(ctx context.Context, userId string) ([]*models.Task, error)
	GetTasksGroupedByListId(ctx context.Context, listIDs []string) (map[string][]*models.Task, error)
	GetTasksGroupedByCreatorId(ctx context.Context, userIDs []string) (map[string][]*models.Task, error)
}

type TaskServiceImpl struct {
	taskRepo TaskRepository
}

func NewTaskService(taskRepo TaskRepository) *TaskServiceImpl {
	return &TaskServiceImpl{
		taskRepo: taskRepo,
	}
}

func (s *TaskServiceImpl) CreateTask(ctx context.Context, title, listId, creatorEmail, description string) (*models.Task, error) {
	dto := models.NewTaskDto(listId, creatorEmail, title, description, false)
	if dto == nil {
		return nil, errors.New("could not create task dto: invalid input")
	}
	return s.taskRepo.Create(ctx, *dto)
}

func (s *TaskServiceImpl) GetTask(ctx context.Context, id string) (*models.Task, error) {
	if id == "" {
		return nil, errors.New("cannot fetch task based on empty ID")
	}
	return s.taskRepo.FetchByID(ctx, id)
}

func (s *TaskServiceImpl) GetTasksBulkedByIDs(ctx context.Context, taskIDs []string) ([]*models.Task, error) {
	if len(taskIDs) == 0 {
		return []*models.Task{}, nil
	}
	return s.taskRepo.FetchByIDsBulk(ctx, taskIDs)
}

func (s *TaskServiceImpl) UpdateTask(ctx context.Context, task *models.Task) error {
	if task == nil {
		return errors.New("could not update task: nil pointer")
	}
	return s.taskRepo.Update(ctx, task)
}

func (s *TaskServiceImpl) DeleteTask(ctx context.Context, id string) (string, error) {
	if id == "" {
		return "", errors.New("could not delete task based on empty ID")
	}
	return s.taskRepo.Delete(ctx, id)
}

func (s *TaskServiceImpl) GetTasks(ctx context.Context) ([]*models.Task, error) {
	return s.taskRepo.FetchAll(ctx)
}

func (s *TaskServiceImpl) GetTasksForList(ctx context.Context, listId string) ([]*models.Task, error) {
	if listId == "" {
		return nil, errors.New("could not get tasks for list: empty list ID")
	}
	tasksMap, err := s.taskRepo.FetchTasksGroupedByListId(ctx, []string{listId})
	if tasks, ok := tasksMap[listId]; ok {
		return tasks, err
	}
	return []*models.Task{}, err
}

func (s *TaskServiceImpl) GetTasksByUser(ctx context.Context, userId string) ([]*models.Task, error) {
	if userId == "" {
		return nil, errors.New("could not get tasks for user: empty user ID")
	}
	tasksMap, err := s.taskRepo.FetchTasksGroupedByCreatorId(ctx, []string{userId})
	if tasks, ok := tasksMap[userId]; ok {
		return tasks, err
	}
	return []*models.Task{}, err
}

func (s *TaskServiceImpl) GetTasksGroupedByListId(ctx context.Context, listIDs []string) (map[string][]*models.Task, error) {
	if listIDs == nil {
		return nil, errors.New("cannot return tasks for nil slice of lists")
	}
	if len(listIDs) == 0 {
		return map[string][]*models.Task{}, nil
	}
	return s.taskRepo.FetchTasksGroupedByListId(ctx, listIDs)
}

func (s *TaskServiceImpl) GetTasksGroupedByCreatorId(ctx context.Context, userIDs []string) (map[string][]*models.Task, error) {
	if userIDs == nil {
		return nil, errors.New("cannot return tasks for nil slice of users")
	}
	if len(userIDs) == 0 {
		return map[string][]*models.Task{}, nil
	}
	return s.taskRepo.FetchTasksGroupedByCreatorId(ctx, userIDs)
}
