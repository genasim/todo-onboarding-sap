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
		INSERT INTO tasks (id, list_id, title, description, is_completed) 
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, creator_id, list_id, title, description, is_completed
	`

	var task models.Task
	err := repo.pool.QueryRow(ctx, query,
		dto.CreatorID, dto.ListID, dto.Title, dto.Description, dto.IsCompleted).Scan(
		&task.ID, &task.CreatorID, &task.ListID, &task.Title, &task.Description, &task.IsCompleted,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to insert task: %w", err)
	}
	return &task, nil
}

func (repo *TaskRepository) FetchByID(ctx context.Context, id string) (*models.Task, error) {
	const query = `
		SELECT id, creator_id, list_id, title, description, is_completed 
		FROM tasks WHERE id = $1
	`

	var task models.Task
	err := repo.pool.QueryRow(ctx, query, id).Scan(
		&task.ID, &task.ListID, &task.Title, &task.Description, &task.IsCompleted)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errors.New("task not found")
		}
		return nil, err
	}
	return &task, nil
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

func (repo *TaskRepository) FetchAll(ctx context.Context) ([]models.Task, error) {
	const query = "SELECT id, list_id, creator_id, title, description, is_completed FROM tasks"

	rows, err := repo.pool.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tasks []models.Task
	for rows.Next() {
		var task models.Task
		if err := rows.Scan(&task.ID, &task.ListID, &task.CreatorID, &task.Title, &task.Description, &task.IsCompleted); err != nil {
			return nil, err
		}
		tasks = append(tasks, task)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return tasks, nil
}

func (repo *TaskRepository) AddToList(ctx context.Context, taskId, listId string) error {
	const query = "UPDATE tasks SET list_id = $1 WHERE id = $2"

	_, err := repo.pool.Exec(ctx, query, listId, taskId)
	return err
}

func (repo *TaskRepository) RemoveFromList(ctx context.Context, taskId string) error {
	const query = "UPDATE tasks SET list_id = NULL WHERE id = $1"

	_, err := repo.pool.Exec(ctx, query, taskId)
	return err
}

func (repo *TaskRepository) FetchAllTasksForList(ctx context.Context, listId string) ([]models.Task, error) {
	const query = "SELECT id, creator_id, title, description, is_completed FROM tasks WHERE list_id = $1"

	rows, err := repo.pool.Query(ctx, query, listId)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tasks []models.Task
	for rows.Next() {
		var task models.Task
		task.ListID = listId
		if err := rows.Scan(&task.ID, &task.CreatorID, &task.Title, &task.Description, &task.IsCompleted); err == nil {
			tasks = append(tasks, task)
		}
	}
	return tasks, rows.Err()
}
