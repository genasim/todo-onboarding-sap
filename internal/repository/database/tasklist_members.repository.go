package database

import (
	"context"
	"fmt"
	"todo-sap-onboarding/internal/models"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type TasklistMembersRepo struct {
	pool *pgxpool.Pool
}

func NewTasklistMembersRepository(pool *pgxpool.Pool) *TasklistMembersRepo {
	return &TasklistMembersRepo{pool: pool}
}

func (t *TasklistMembersRepo) AddMembersToList(ctx context.Context, listID string, userIDs []string) error {
	const query = `INSERT INTO tasklist_users_join (list_id, user_id) VALUES ($1, $2)`

	batch := &pgx.Batch{}
	for _, memberID := range userIDs {
		batch.Queue(query, listID, memberID)
	}
	br := t.pool.SendBatch(ctx, batch)
	if err := br.Close(); err != nil {
		return fmt.Errorf("failed to batch insert %d members to tasklist with id %s: %w",
			len(userIDs), listID, err)
	}
	return nil
}

func (t *TasklistMembersRepo) RemoveMembersFromList(ctx context.Context, listID string, userIDs []string) error {
	const query = "DELETE FROM tasklist_users_join WHERE list_id = $1 AND user_id = $2;"

	batch := &pgx.Batch{}
	for _, memberID := range userIDs {
		batch.Queue(query, listID, memberID)
	}
	br := t.pool.SendBatch(ctx, batch)
	if err := br.Close(); err != nil {
		return fmt.Errorf("failed to batch delete %d members from tasklist with id %s: %w",
			len(userIDs), listID, err)
	}
	return nil
}

func (t *TasklistMembersRepo) GetListsGroupedByMemberId(ctx context.Context, userIDs []string) (map[string][]*models.TaskList, error) {
	const query = `
		SELECT tl.id, tl.owner_id, tl.title, tl.description, j.user_id FROM tasklist_users_join AS j
		JOIN task_lists AS tl ON tl.id = j.list_id
		WHERE j.user_id = ANY($1);`

	rows, err := t.pool.Query(ctx, query, userIDs)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch lists for members with ids %s", userIDs)
	}
	defer rows.Close()

	groupedLists := make(map[string][]*models.TaskList)
	for _, listID := range userIDs {
		groupedLists[listID] = []*models.TaskList{}
	}

	for rows.Next() {
		var list models.TaskList
		var userId string
		if err = rows.Scan(&list.ID, &list.OwnerID, &list.Title, &list.Description, &userId); err != nil {
			return nil, fmt.Errorf("failed to scan tasklist row: %w", err)
		}
		groupedLists[userId] = append(groupedLists[userId], &list)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating over tasklist rows: %w", err)
	}
	return groupedLists, nil
}

func (t *TasklistMembersRepo) GetMembersGroupedByListId(ctx context.Context, listIDs []string) (map[string][]*models.User, error) {
	const query = `
		SELECT u.id, u.email, u.name, j.list_id
		FROM users u
		JOIN tasklist_users_join j ON u.id = j.user_id
		WHERE j.list_id = ANY($1);`

	memberRows, err := t.pool.Query(ctx, query, listIDs)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch members for lists: %w", err)
	}
	defer memberRows.Close()

	groupedMembers := make(map[string][]*models.User)
	for _, listID := range listIDs {
		groupedMembers[listID] = []*models.User{}
	}

	for memberRows.Next() {
		var user models.User
		var listID string
		if err = memberRows.Scan(&user.ID, &user.Email, &user.Name, &listID); err != nil {
			return nil, fmt.Errorf("failed to scan member row: %w", err)
		}
		groupedMembers[listID] = append(groupedMembers[listID], &user)
	}

	if err = memberRows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating over member rows: %w", err)
	}
	return groupedMembers, nil
}

func (t *TasklistMembersRepo) IsUserMemberOfTaskList(ctx context.Context, listID, userID string) (bool, error) {
	const query = `
			SELECT EXISTS (
				SELECT 1 FROM tasklist_users_join
				WHERE list_id = $1 AND user_id = $2
			);`

	var isMember bool
	err := t.pool.QueryRow(ctx, query, listID, userID).Scan(&isMember)
	if err != nil {
		return false, fmt.Errorf("failed to check if user with id %s is member of list with id %s: %w", userID, listID, err)
	}
	return isMember, nil
}
