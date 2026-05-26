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

func (r *TaskListRepo) Create(ctx context.Context, list models.TaskListDto) (models.TaskList, error) {
	const query = `
		INSERT INTO task_lists (name, owner_email, member_emails) 
		VALUES ($1, $2, $3)
		RETURNING id, name, owner_email, member_emails;
	`

	var result models.TaskList
	err := r.pool.QueryRow(ctx, query,
		list.Name, list.OwnerEmail, list.MemberEmails,
	).Scan(&result.ID, &result.Name, &result.OwnerEmail, &result.MemberEmails)

	if err != nil {
		return models.TaskList{}, fmt.Errorf("failed to create tasks list: %w", err)
	}

	return result, nil
}

func (r *TaskListRepo) GetByID(ctx context.Context, id string) (models.TaskList, error) {
	const query = `
		SELECT id, name, owner_email, member_emails FROM task_lists WHERE id = $1;
	`

	var list models.TaskList
	err := r.pool.QueryRow(ctx, query, id).Scan(&list.ID, &list.Name, &list.OwnerEmail, &list.MemberEmails)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return models.TaskList{}, fmt.Errorf("task list with ID %s not found", id)
		}
		return models.TaskList{}, err
	}
	return list, nil
}

func (r *TaskListRepo) Update(ctx context.Context, list models.TaskList) error {
	_, err := r.pool.Exec(ctx, "UPDATE task_lists SET name = $1, owner_email = $2, member_emails = $3 WHERE id = $4", list.Name, list.OwnerEmail, list.MemberEmails, list.ID)
	return err
}

func (r *TaskListRepo) Delete(ctx context.Context, id string) error {
	_, err := r.pool.Exec(ctx, "DELETE FROM task_lists WHERE id = $1", id)
	return err
}
