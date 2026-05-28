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

func (r *TaskListRepo) Create(ctx context.Context, list models.TaskListDto) (*models.TaskList, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return &models.TaskList{}, fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	const insertListQuery = `
		INSERT INTO task_lists (owner_id, title, description) 
		VALUES ($1, $2, $3)
		RETURNING id;
	`

	var newListID string
	err = tx.QueryRow(ctx, insertListQuery, list.OwnerID, list.Title, list.Description).Scan(&newListID)
	if err != nil {
		return &models.TaskList{}, fmt.Errorf("failed to insert task list: %w", err)
	}

	if len(list.MemberIDs) > 0 {
		const insertMemberQuery = `
			INSERT INTO tasklist_users_join (list_id, user_id)
			VALUES ($1, $2)
			ON CONFLICT DO NOTHING;
		`

		batch := &pgx.Batch{}
		for _, memberID := range list.MemberIDs {
			batch.Queue(insertMemberQuery, newListID, memberID)
		}
		br := tx.SendBatch(ctx, batch)
		defer br.Close()
	}

	if err := tx.Commit(ctx); err != nil {
		return &models.TaskList{}, fmt.Errorf("failed to commit transaction: %w", err)
	}

	return &models.TaskList{
		ID:          newListID,
		Title:       list.Title,
		Description: list.Description,
		OwnerID:     list.OwnerID,
		Members:     []models.User{}, // Excluded from creation return to save an extra db join.
	}, nil
}

func (r *TaskListRepo) FetchByID(ctx context.Context, id string) (*models.TaskList, error) {
	const query = "SELECT id, title, description, owner_id FROM task_lists WHERE id = $1;"

	var list models.TaskList
	err := r.pool.QueryRow(ctx, query, id).Scan(&list.ID, &list.Title, &list.Description, &list.OwnerID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return &models.TaskList{}, fmt.Errorf("task list with ID %s not found", id)
		}
		return &models.TaskList{}, err
	}

	return r.populateTaskList(ctx, &list)
}

func (r *TaskListRepo) Update(ctx context.Context, list *models.TaskList) error {
	const query = `
		UPDATE task_lists SET title = $1, description = $2, owner_id = $3
		WHERE id = $4;
	`
	_, err := r.pool.Exec(ctx, query, list.Title, list.Description, list.OwnerID, list.ID)
	return err
}

func (r *TaskListRepo) Delete(ctx context.Context, tasklistID string) (string, error) {
	const query = `
		DELETE FROM task_lists WHERE id = $1;
	`

	_, err := r.pool.Exec(ctx, query, tasklistID)
	return tasklistID, err
}

func (r *TaskListRepo) FetchAll(ctx context.Context) ([]models.TaskList, error) {
	const query = `
		SELECT id, title, description, owner_id FROM task_lists;
	`
	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var lists []models.TaskList
	for rows.Next() {
		var list models.TaskList
		if err := rows.Scan(&list.ID, &list.Title, &list.Description, &list.OwnerID); err != nil {
			return nil, err
		}
		populatedList, err := r.populateTaskList(ctx, &list)
		if err != nil {
			return nil, err
		}
		lists = append(lists, *populatedList)
	}
	return lists, rows.Err()
}

func (r *TaskListRepo) AddUserToList(ctx context.Context, listId, userId string) error {
	const query = `
		INSERT INTO tasklist_users_join (user_id, list_id)
		VALUES ($1, $2)
		ON CONFLICT DO NOTHING;
	`

	_, err := r.pool.Exec(ctx, query, userId, listId)
	return err
}

func (r *TaskListRepo) RemoveUserFromList(ctx context.Context, listID, userID string) error {
	const query = "DELETE FROM tasklist_users_join WHERE list_id = $1 AND user_id = $2;"

	_, err := r.pool.Exec(ctx, query, listID, userID)
	return err
}

func (r *TaskListRepo) GetListUsers(ctx context.Context, listId string) ([]models.User, error) {
	const query = `
		SELECT u.id, u.email, u.name FROM tasklist_users_join
		JOIN users AS u ON tasklist_users_join.user_id = u.id
		WHERE list_id = $1;
	`

	rows, err := r.pool.Query(ctx, query, listId)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []models.User
	for rows.Next() {
		var user models.User
		if err := rows.Scan(&user.ID, &user.Email, &user.Name); err == nil {
			users = append(users, user)
		}
	}
	return users, rows.Err()
}

func (r *TaskListRepo) populateTaskList(ctx context.Context, list *models.TaskList) (*models.TaskList, error) {
	const membersQuery = `
		SELECT u.id, u.email, u.name 
		FROM users u
		JOIN tasklist_users_join j ON u.id = j.user_id
		WHERE j.list_id = $1;
	`
	rows, err := r.pool.Query(ctx, membersQuery, list.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch task list members: %w", err)
	}
	defer rows.Close()

	list.Members = []models.User{}
	for rows.Next() {
		var u models.User
		if err := rows.Scan(&u.ID, &u.Email, &u.Name); err == nil {
			list.Members = append(list.Members, u)
		}
	}

	const tasksQuery = `
		SELECT id, creator_id, list_id, title, description, is_completed
		FROM tasks AS t WHERE t.list_id = $1;
	`
	rows, err = r.pool.Query(ctx, tasksQuery, list.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch task list tasks: %w", err)
	}
	defer rows.Close()

	list.Tasks = []models.Task{}
	for rows.Next() {
		var t models.Task
		if err := rows.Scan(&t.ID, &t.CreatorID, &t.ListID, &t.Title, &t.Description, &t.IsCompleted); err == nil {
			list.Tasks = append(list.Tasks, t)
		}
	}

	return list, nil
}
