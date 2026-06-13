package database

import (
	"context"
	"errors"
	"fmt"
	"todo-sap-onboarding/internal/models"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type TaskRepository struct {
	pool *pgxpool.Pool
}

func NewTaskRepository(pool *pgxpool.Pool) *TaskRepository {
	return &TaskRepository{
		pool: pool,
	}
}

func (repo *TaskRepository) Create(ctx context.Context, dto models.TaskDto) (*models.Task, error) {
	const query = `
		INSERT INTO tasks (list_id, creator_id, title, description, is_completed) 
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, creator_id, list_id, title, description, is_completed
	`

	var task models.Task
	err := repo.pool.QueryRow(ctx, query,
		dto.ListID, dto.CreatorID, dto.Title, dto.Description, dto.IsCompleted).Scan(
		&task.ID, &task.CreatorID, &task.ListID, &task.Title, &task.Description, &task.IsCompleted,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to insert task: %w", err)
	}
	return &task, nil
}

func (repo *TaskRepository) FetchByID(ctx context.Context, id string) (*models.Task, error) {
	const query = "SELECT id, list_id, creator_id, title, description, is_completed FROM tasks WHERE id = $1;"

	var task models.Task
	err := repo.pool.QueryRow(ctx, query, id).Scan(
		&task.ID, &task.ListID, &task.CreatorID, &task.Title, &task.Description, &task.IsCompleted)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("task with id %s not found: %w", id, err)
		}
		return nil, err
	}
	return &task, nil
}

func (repo *TaskRepository) FetchByIDsBulk(ctx context.Context, ids []string) (tasks []*models.Task, taskErrors []error) {
	const query = "SELECT id, list_id, creator_id, title, description, is_completed FROM tasks WHERE id = ANY($1);"
	rows, err := repo.pool.Query(ctx, query, ids)
	if err != nil {
		return nil, []error{err}
	}
	defer rows.Close()

	for rows.Next() {
		var task models.Task
		if err := rows.Scan(&task.ID, &task.ListID, &task.CreatorID, &task.Title, &task.Description, &task.IsCompleted); err != nil {
			tasks = append(tasks, nil)
			taskErrors = append(taskErrors, err)
		} else {
			tasks = append(tasks, &task)
			taskErrors = append(taskErrors, nil)
		}
	}

	if err = rows.Err(); err != nil {
		return nil, []error{err}
	}

	return
}

func (repo *TaskRepository) Update(ctx context.Context, entity *models.Task) error {
	const query = `
		UPDATE tasks SET title = $1, description = $2, is_completed = $3, list_id = $4
    	WHERE id = $5
	`

	_, err := repo.pool.Exec(ctx, query,
		entity.Title, entity.Description, entity.IsCompleted, entity.ListID, entity.ID)
	return err
}

func (repo *TaskRepository) Delete(ctx context.Context, id string) (string, error) {
	const query = "DELETE FROM tasks WHERE id = $1"

	_, err := repo.pool.Exec(ctx, query, id)
	if err != nil {
		return "", err
	}

	return id, nil
}

func (repo *TaskRepository) FetchAll(ctx context.Context) ([]*models.Task, error) {
	const query = "SELECT id, list_id, creator_id, title, description, is_completed FROM tasks"
	return repo.fetchTasks(ctx, query)
}

func (repo *TaskRepository) FetchAllTasksForList(ctx context.Context, listId string) ([]*models.Task, error) {
	const query = "SELECT id, list_id, creator_id, title, description, is_completed FROM tasks WHERE list_id = $1"
	return repo.fetchTasks(ctx, query, listId)
}

func (repo *TaskRepository) FetchAllTasksForUser(ctx context.Context, userId string) ([]*models.Task, error) {
	const query = "SELECT id, list_id, creator_id, title, description, is_completed FROM tasks WHERE creator_id = $1"
	return repo.fetchTasks(ctx, query, userId)
}

func (repo *TaskRepository) FetchTasksGroupedByListId(ctx context.Context, listIDs []string) (map[string][]*models.Task, error) {
	const query = `
		SELECT id, creator_id, list_id, title, description, is_completed 
		FROM tasks 
		WHERE list_id = ANY($1);`

	tasks, err := repo.fetchTasks(ctx, query, listIDs)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch tasks for lists: %w", err)
	}

	groupedTasks := make(map[string][]*models.Task)
	for _, id := range listIDs {
		groupedTasks[id] = []*models.Task{}
	}

	for _, task := range tasks {
		groupedTasks[task.ListID] = append(groupedTasks[task.ListID], task)
	}
	return groupedTasks, nil
}

func (repo *TaskRepository) FetchTasksGroupedByCreatorId(ctx context.Context, userIDs []string) (map[string][]*models.Task, error) {
	const query = `
		SELECT id, creator_id, list_id, title, description, is_completed 
		FROM tasks 
		WHERE creator_id = ANY($1);`

	tasks, err := repo.fetchTasks(ctx, query, userIDs)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch tasks for users: %w", err)
	}

	groupedTasks := make(map[string][]*models.Task)
	for _, id := range userIDs {
		groupedTasks[id] = []*models.Task{}
	}

	for _, task := range tasks {
		groupedTasks[task.CreatorID] = append(groupedTasks[task.CreatorID], task)
	}
	return groupedTasks, nil
}

func (repo *TaskRepository) fetchTasks(ctx context.Context, query string, args ...any) ([]*models.Task, error) {
	rows, err := repo.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	tasks := []*models.Task{}
	for rows.Next() {
		var task models.Task
		if err := rows.Scan(&task.ID, &task.ListID, &task.CreatorID, &task.Title, &task.Description, &task.IsCompleted); err != nil {
			return nil, err
		}
		tasks = append(tasks, &task)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return tasks, nil
}
