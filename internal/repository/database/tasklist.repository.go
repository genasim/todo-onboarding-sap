package database

import (
	"context"
	"errors"
	"fmt"
	"todo-sap-onboarding/internal/models"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type TaskListRepo struct {
	pool *pgxpool.Pool
}

func NewTaskListRepo(pool *pgxpool.Pool) *TaskListRepo {
	return &TaskListRepo{pool: pool}
}

func (r *TaskListRepo) Create(ctx context.Context, listDto models.TaskListDto) (*models.TaskList, error) {
	const query = `
		INSERT INTO task_lists (owner_id, title, description) 
		VALUES ((SELECT id FROM users WHERE email = $1), $2, $3)
		RETURNING id, owner_id;`

	var newListID, ownerId string
	err := r.pool.QueryRow(ctx, query, listDto.OwnerEmail, listDto.Title, listDto.Description).Scan(&newListID, &ownerId)
	if err != nil {
		return nil, fmt.Errorf("failed to insert task list: %w", err)
	}

	tasklist := models.TaskList{
		ID:          newListID,
		Title:       listDto.Title,
		Description: listDto.Description,
		OwnerID:     ownerId,
	}
	return &tasklist, nil
}

func (r *TaskListRepo) FetchByID(ctx context.Context, id string) (*models.TaskList, error) {
	const query = "SELECT id, title, description, owner_id FROM task_lists WHERE id = $1;"

	var list models.TaskList
	err := r.pool.QueryRow(ctx, query, id).Scan(&list.ID, &list.Title, &list.Description, &list.OwnerID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("task list with ID %s not found: %w", id, err)
		}
		return nil, err
	}

	return &list, nil
}

func (r *TaskListRepo) FetchByIDsBulk(ctx context.Context, ids []string) ([]*models.TaskList, error) {
	const query = "SELECT id, title, description, owner_id FROM task_lists WHERE id = ANY($1);"
	return r.fetchAll(ctx, query, ids)
}

func (r *TaskListRepo) FetchAll(ctx context.Context) ([]*models.TaskList, error) {
	const listsQuery = "SELECT id, title, description, owner_id FROM task_lists;"
	return r.fetchAll(ctx, listsQuery)
}

func (r *TaskListRepo) FetchByOwner(ctx context.Context, ownerID string) ([]*models.TaskList, error) {
	const query = "SELECT id, title, description, owner_id FROM task_lists WHERE owner_id = $1;"
	return r.fetchAll(ctx, query, ownerID)
}

func (r *TaskListRepo) Update(ctx context.Context, list *models.TaskList) error {
	const query = `
		UPDATE task_lists SET title = $1, description = $2, owner_id = $3
		WHERE id = $4;`

	_, err := r.pool.Exec(ctx, query, list.Title, list.Description, list.OwnerID, list.ID)
	return err
}

func (r *TaskListRepo) Delete(ctx context.Context, tasklistID string) (string, error) {
	const query = "DELETE FROM task_lists WHERE id = $1;"

	_, err := r.pool.Exec(ctx, query, tasklistID)
	if err != nil {
		return "", fmt.Errorf("failed to delete task list: %w", err)
	}
	return tasklistID, nil
}

func (r *TaskListRepo) IsUserOwnerOfListByEmail(ctx context.Context, listID, userEmail string) (bool, error) {
	const query = `
			SELECT EXISTS (
				SELECT 1 FROM task_lists tl
				JOIN users u ON tl.owner_id = u.id
				WHERE tl.id = $1 AND u.email = $2
			);`

	var isOwner bool
	err := r.pool.QueryRow(ctx, query, listID, userEmail).Scan(&isOwner)
	return isOwner, err
}

func (r *TaskListRepo) fetchAll(ctx context.Context, query string, args ...any) ([]*models.TaskList, error) {
	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch task lists by ids: %w", err)
	}
	defer rows.Close()

	lists := []*models.TaskList{}
	for rows.Next() {
		var list models.TaskList
		if err = rows.Scan(&list.ID, &list.Title, &list.Description, &list.OwnerID); err != nil {
			return nil, fmt.Errorf("failed to scan task list: %w", err)
		}
		lists = append(lists, &list)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return lists, nil
}
