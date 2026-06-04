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
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	const insertListQuery = `
		INSERT INTO task_lists (owner_id, title, description) 
		VALUES ($1, $2, $3)
		RETURNING id;
	`

	var newListID string
	err = tx.QueryRow(ctx, insertListQuery, listDto.OwnerID, listDto.Title, listDto.Description).Scan(&newListID)
	if err != nil {
		return nil, fmt.Errorf("failed to insert task list: %w", err)
	}

	const insertMemberQuery = `
			INSERT INTO tasklist_users_join (list_id, user_id)
			VALUES ($1, $2)`
	batch := &pgx.Batch{}
	batch.Queue(insertMemberQuery, newListID, listDto.OwnerID)

	if len(listDto.MemberIDs) > 0 {
		for _, memberID := range listDto.MemberIDs {
			batch.Queue(insertMemberQuery, newListID, memberID)
		}
	}
	br := tx.SendBatch(ctx, batch)
	if err = br.Close(); err != nil {
		return nil, fmt.Errorf("failed on batch insert for members: %w", err)
	}

	if err = tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("failed to commit transaction: %w", err)
	}

	members, err := r.GetListUsers(ctx, newListID)
	if err != nil {
		return nil, fmt.Errorf("task list created, but failed to fetch members: %w", err)
	}
	tasklist := models.TaskList{
		ID:          newListID,
		Title:       listDto.Title,
		Description: listDto.Description,
		OwnerID:     listDto.OwnerID,
		Members:     members,
		Tasks:       []models.Task{}, // A new list has no tasks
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
	const query = "DELETE FROM task_lists WHERE id = $1;"

	_, err := r.pool.Exec(ctx, query, tasklistID)
	if err != nil {
		return "", fmt.Errorf("failed to delete task list: %w", err)
	}
	return tasklistID, nil
}

func (r *TaskListRepo) FetchAll(ctx context.Context) ([]models.TaskList, error) {
	const listsQuery = "SELECT id, title, description, owner_id FROM task_lists;"
	rows, err := r.pool.Query(ctx, listsQuery)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch task lists: %w", err)
	}
	defer rows.Close()

	listMap := make(map[string]*models.TaskList)
	var listIDs []string

	for rows.Next() {
		var list models.TaskList
		if err := rows.Scan(&list.ID, &list.Title, &list.Description, &list.OwnerID); err != nil {
			return nil, fmt.Errorf("failed to scan task list: %w", err)
		}
		list.Members = []models.User{}
		list.Tasks = []models.Task{}
		listMap[list.ID] = &list
		listIDs = append(listIDs, list.ID)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	if len(listIDs) == 0 {
		return []models.TaskList{}, nil
	}

	const membersQuery = `
		SELECT u.id, u.email, u.name, j.list_id
		FROM users u
		JOIN tasklist_users_join j ON u.id = j.user_id
		WHERE j.list_id = ANY($1);
	`
	memberRows, err := r.pool.Query(ctx, membersQuery, listIDs)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch members for lists: %w", err)
	}
	defer memberRows.Close()

	for memberRows.Next() {
		var user models.User
		var listID string
		if err := memberRows.Scan(&user.ID, &user.Email, &user.Name, &listID); err == nil {
			if list, ok := listMap[listID]; ok {
				list.Members = append(list.Members, user)
			}
		}
	}

	const tasksQuery = `SELECT id, creator_id, list_id, title, description, is_completed FROM tasks WHERE list_id = ANY($1);`
	taskRows, err := r.pool.Query(ctx, tasksQuery, listIDs)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch tasks for lists: %w", err)
	}
	defer taskRows.Close()

	for taskRows.Next() {
		var task models.Task
		if err := taskRows.Scan(&task.ID, &task.CreatorID, &task.ListID, &task.Title, &task.Description, &task.IsCompleted); err == nil {
			if list, ok := listMap[task.ListID]; ok {
				list.Tasks = append(list.Tasks, task)
			}
		}
	}

	finalLists := make([]models.TaskList, 0, len(listMap))
	for _, id := range listIDs {
		finalLists = append(finalLists, *listMap[id])
	}

	return finalLists, nil
}

func (r *TaskListRepo) AddUserToList(ctx context.Context, listId, userId string) error {
	const query = `
		INSERT INTO tasklist_users_join (user_id, list_id)
		VALUES ($1, $2)`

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
		return nil, fmt.Errorf("failed to fetch task list users: %w", err)
	}
	defer rows.Close()

	users := []models.User{}
	for rows.Next() {
		var user models.User
		if err := rows.Scan(&user.ID, &user.Email, &user.Name); err == nil {
			users = append(users, user)
		}
	}
	return users, rows.Err()
}

func (r *TaskListRepo) GetListTasks(ctx context.Context, listId string) ([]models.Task, error) {
	const tasksQuery = `
		SELECT id, creator_id, list_id, title, description, is_completed
		FROM tasks AS t WHERE t.list_id = $1;
	`
	rows, err := r.pool.Query(ctx, tasksQuery, listId)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch task list tasks: %w", err)
	}
	defer rows.Close()

	tasks := []models.Task{}
	for rows.Next() {
		var t models.Task
		if err := rows.Scan(&t.ID, &t.CreatorID, &t.ListID, &t.Title, &t.Description, &t.IsCompleted); err == nil {
			tasks = append(tasks, t)
		}
	}

	return tasks, rows.Err()
}

func (r *TaskListRepo) populateTaskList(ctx context.Context, list *models.TaskList) (*models.TaskList, error) {
	tasks, err := r.GetListTasks(ctx, list.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch task list tasks: %w", err)
	}
	list.Tasks = tasks

	members, err := r.GetListUsers(ctx, list.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch task list members: %w", err)
	}
	list.Members = members

	return list, nil
}
