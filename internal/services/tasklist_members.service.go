package services

import (
	"context"
	"errors"
	"todo-sap-onboarding/internal/models"
)

type TasklistMembersRepository interface {
	AddMembersToList(ctx context.Context, listID string, userIDs []string) error
	RemoveMembersFromList(ctx context.Context, listID string, userIDs []string) error
	GetListsGroupedByMemberId(ctx context.Context, memberIDs []string) (map[string][]*models.TaskList, error)
	GetMembersGroupedByListId(ctx context.Context, listIDs []string) (map[string][]*models.User, error)
	IsUserMemberOfTaskList(ctx context.Context, listID, userID string) (bool, error)
}

type TasklistMembersService interface {
	AddUsersToList(ctx context.Context, listID string, userIDs []string) error
	AddUserToList(ctx context.Context, listID, userID string) error
	RemoveUsersFromList(ctx context.Context, listID string, userIDs []string) error
	RemoveUserFromList(ctx context.Context, listID, userID string) error
	GetListMembers(ctx context.Context, listId string) ([]*models.User, error)
	GetListsGroupedByMemberId(ctx context.Context, userIDs []string) (map[string][]*models.TaskList, error)
	GetUsersGroupedByListId(ctx context.Context, listIDs []string) (map[string][]*models.User, error)
	IsUserMemberOfList(ctx context.Context, listID, userID string) (bool, error)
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
	if userID == "" {
		return errors.New("cannot add user to task list with empty userId")
	}
	if listID == "" {
		return errors.New("cannot add user to task list with empty listId")
	}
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
	if userID == "" {
		return errors.New("cannot remove user from task list with empty userId")
	}
	if listID == "" {
		return errors.New("cannot remove user from task list with empty listId")
	}
	return t.RemoveUsersFromList(ctx, listID, []string{userID})
}

func (t *TasklistMembersServiceImpl) GetListMembers(ctx context.Context, listId string) ([]*models.User, error) {
	if listId == "" {
		return nil, errors.New("could not get list users: empty list ID")
	}
	listsMap, err := t.tasklistMembersRepo.GetMembersGroupedByListId(ctx, []string{listId})
	return listsMap[listId], err
}

func (t *TasklistMembersServiceImpl) GetListsGroupedByMemberId(ctx context.Context, userIDs []string) (map[string][]*models.TaskList, error) {
	if userIDs == nil {
		return nil, errors.New("could not get lists for nil slice of members")
	}
	if len(userIDs) == 0 {
		return map[string][]*models.TaskList{}, nil
	}
	return t.tasklistMembersRepo.GetListsGroupedByMemberId(ctx, userIDs)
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

func (t *TasklistMembersServiceImpl) IsUserMemberOfList(ctx context.Context, listID, userID string) (bool, error) {
	if listID == "" {
		return false, errors.New("cannot check if user is member of list with empty listId")
	}
	if userID == "" {
		return false, errors.New("cannot check if user is member of list with empty userId")
	}
	return t.tasklistMembersRepo.IsUserMemberOfTaskList(ctx, listID, userID)
}
