package services

import (
	"context"
	"errors"
	"todo-sap-onboarding/internal/models"
)

type TasklistMembersRepository interface {
	AddMembersToList(ctx context.Context, listID string, userIDs []string) error
	RemoveMembersFromList(ctx context.Context, listID string, userIDs []string) error
	GetListMembers(ctx context.Context, listId string) ([]*models.User, error)
	GetListsForMember(ctx context.Context, userId string) ([]*models.TaskList, error)
	GetMembersGroupedByListId(ctx context.Context, listIDs []string) (map[string][]*models.User, error)
}

type TasklistMembersService interface {
	AddUsersToList(ctx context.Context, listID string, userIDs []string) error
	AddUserToList(ctx context.Context, listID, userID string) error
	RemoveUsersFromList(ctx context.Context, listID string, userIDs []string) error
	RemoveUserFromList(ctx context.Context, listID, userID string) error
	GetListMembers(ctx context.Context, listId string) ([]*models.User, error)
	GetListsForMember(ctx context.Context, userId string) ([]*models.TaskList, error)
	GetUsersGroupedByListId(ctx context.Context, listId []string) (map[string][]*models.User, error)
}

type TasklistMembersServiceImpl struct {
	tasklistMembersRepo TasklistMembersRepository
}

func NewTasklistMembersService(tasklistMembersRepo TasklistMembersRepository) *TasklistMembersServiceImpl {
	return &TasklistMembersServiceImpl{tasklistMembersRepo: tasklistMembersRepo}
}

func (t *TasklistMembersServiceImpl) AddUsersToList(ctx context.Context, listID string, userIDs []string) error {
	if listID == "" {
		return errors.New("cannot add users to task list with empty listId")
	}

	if userIDs == nil {
		return errors.New("cannot add users with nil userIds to task list")
	}

	if len(userIDs) == 0 {
		return nil
	}
	return t.tasklistMembersRepo.AddMembersToList(ctx, listID, userIDs)
}

func (t *TasklistMembersServiceImpl) AddUserToList(ctx context.Context, listID, userID string) error {
	return t.AddUsersToList(ctx, listID, []string{userID})
}

func (t *TasklistMembersServiceImpl) RemoveUsersFromList(ctx context.Context, listID string, userIDs []string) error {
	if listID == "" {
		return errors.New("cannot remove users from task list with empty listId")
	}
	if userIDs == nil {
		return errors.New("cannot remove users with nil userIds from task list")
	}
	if len(userIDs) == 0 {
		return nil
	}
	return t.tasklistMembersRepo.RemoveMembersFromList(ctx, listID, userIDs)
}

func (t *TasklistMembersServiceImpl) RemoveUserFromList(ctx context.Context, listID, userID string) error {
	return t.RemoveUsersFromList(ctx, listID, []string{userID})
}

func (t *TasklistMembersServiceImpl) GetListMembers(ctx context.Context, listId string) ([]*models.User, error) {
	if listId == "" {
		return nil, errors.New("could not get list users: empty list ID")
	}
	return t.tasklistMembersRepo.GetListMembers(ctx, listId)
}

func (t *TasklistMembersServiceImpl) GetListsForMember(ctx context.Context, userId string) ([]*models.TaskList, error) {
	if userId == "" {
		return nil, errors.New("could not get lists for user: empty user ID")
	}
	return t.tasklistMembersRepo.GetListsForMember(ctx, userId)
}

func (t *TasklistMembersServiceImpl) GetUsersGroupedByListId(ctx context.Context, listIDs []string) (map[string][]*models.User, error) {
	if listIDs == nil {
		return nil, errors.New("cannot return users for nil slice of lists")
	}
	if len(listIDs) == 0 {
		return map[string][]*models.User{}, nil
	}
	return t.tasklistMembersRepo.GetMembersGroupedByListId(ctx, listIDs)
}
