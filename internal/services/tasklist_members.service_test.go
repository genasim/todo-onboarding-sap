package services_test

import (
	"context"
	"errors"
	"testing"
	"todo-sap-onboarding/internal/mocks"
	"todo-sap-onboarding/internal/models"
	"todo-sap-onboarding/internal/services"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestTasklistMembersService_AddUsersToList(t *testing.T) {
	t.Parallel()
	const (
		listID = "list-1"
	)
	userIDs := []string{"user-1", "user-2"}

	t.Run("should add users to list successfully", func(t *testing.T) {
		t.Parallel()
		mockRepo := mocks.NewMockTasklistMembersRepository(t)
		service := services.NewTasklistMembersService(mockRepo)

		mockRepo.EXPECT().AddMembersToList(mock.Anything, listID, userIDs).Return(nil).Once()

		err := service.AddUsersToList(context.Background(), listID, userIDs)

		assert.NoError(t, err)
	})

	t.Run("should return error for empty list ID", func(t *testing.T) {
		t.Parallel()
		mockRepo := mocks.NewMockTasklistMembersRepository(t)
		service := services.NewTasklistMembersService(mockRepo)

		err := service.AddUsersToList(context.Background(), "", userIDs)

		assert.Error(t, err)
		mockRepo.AssertNotCalled(t, "AddMembersToList")
	})

	t.Run("should return error for nil user IDs", func(t *testing.T) {
		t.Parallel()
		mockRepo := mocks.NewMockTasklistMembersRepository(t)
		service := services.NewTasklistMembersService(mockRepo)

		err := service.AddUsersToList(context.Background(), listID, nil)

		assert.Error(t, err)
		mockRepo.AssertNotCalled(t, "AddMembersToList")
	})

	t.Run("should not call repository for empty user IDs", func(t *testing.T) {
		t.Parallel()
		mockRepo := mocks.NewMockTasklistMembersRepository(t)
		service := services.NewTasklistMembersService(mockRepo)

		err := service.AddUsersToList(context.Background(), listID, []string{})

		assert.NoError(t, err)
		mockRepo.AssertNotCalled(t, "AddMembersToList")
	})

	t.Run("should return error when repository fails", func(t *testing.T) {
		t.Parallel()
		mockRepo := mocks.NewMockTasklistMembersRepository(t)
		service := services.NewTasklistMembersService(mockRepo)

		repoError := errors.New("database error")
		mockRepo.EXPECT().AddMembersToList(mock.Anything, listID, userIDs).Return(repoError).Once()

		err := service.AddUsersToList(context.Background(), listID, userIDs)

		assert.ErrorIs(t, err, repoError)
	})
}

func TestTasklistMembersService_AddUserToList(t *testing.T) {
	t.Parallel()
	const (
		listID = "list-1"
		userID = "user-1"
	)

	t.Run("should add single user to list successfully", func(t *testing.T) {
		t.Parallel()
		mockRepo := mocks.NewMockTasklistMembersRepository(t)
		service := services.NewTasklistMembersService(mockRepo)

		mockRepo.EXPECT().AddMembersToList(mock.Anything, listID, []string{userID}).Return(nil).Once()

		err := service.AddUserToList(context.Background(), listID, userID)

		assert.NoError(t, err)
	})

	t.Run("should return error for empty list ID", func(t *testing.T) {
		t.Parallel()
		mockRepo := mocks.NewMockTasklistMembersRepository(t)
		service := services.NewTasklistMembersService(mockRepo)

		err := service.AddUserToList(context.Background(), "", userID)

		assert.Error(t, err)
		mockRepo.AssertNotCalled(t, "AddMembersToList")
	})

	t.Run("should return error for empty user ID", func(t *testing.T) {
		t.Parallel()
		mockRepo := mocks.NewMockTasklistMembersRepository(t)
		service := services.NewTasklistMembersService(mockRepo)

		err := service.AddUserToList(context.Background(), listID, "")

		assert.Error(t, err)
		mockRepo.AssertNotCalled(t, "AddMembersToList")
	})
}

func TestTasklistMembersService_RemoveUsersFromList(t *testing.T) {
	t.Parallel()
	const (
		listID = "list-1"
	)
	userIDs := []string{"user-1", "user-2"}

	t.Run("should remove users from list successfully", func(t *testing.T) {
		t.Parallel()
		mockRepo := mocks.NewMockTasklistMembersRepository(t)
		service := services.NewTasklistMembersService(mockRepo)

		mockRepo.EXPECT().RemoveMembersFromList(mock.Anything, listID, userIDs).Return(nil).Once()

		err := service.RemoveUsersFromList(context.Background(), listID, userIDs)

		assert.NoError(t, err)
	})

	t.Run("should return error for empty list ID", func(t *testing.T) {
		t.Parallel()
		mockRepo := mocks.NewMockTasklistMembersRepository(t)
		service := services.NewTasklistMembersService(mockRepo)

		err := service.RemoveUsersFromList(context.Background(), "", userIDs)

		assert.Error(t, err)
		mockRepo.AssertNotCalled(t, "RemoveMembersFromList")
	})

	t.Run("should return error for nil user IDs", func(t *testing.T) {
		t.Parallel()
		mockRepo := mocks.NewMockTasklistMembersRepository(t)
		service := services.NewTasklistMembersService(mockRepo)

		err := service.RemoveUsersFromList(context.Background(), listID, nil)

		assert.Error(t, err)
		mockRepo.AssertNotCalled(t, "RemoveMembersFromList")
	})

	t.Run("should not call repository for empty user IDs", func(t *testing.T) {
		t.Parallel()
		mockRepo := mocks.NewMockTasklistMembersRepository(t)
		service := services.NewTasklistMembersService(mockRepo)

		err := service.RemoveUsersFromList(context.Background(), listID, []string{})

		assert.NoError(t, err)
		mockRepo.AssertNotCalled(t, "RemoveMembersFromList")
	})

	t.Run("should return error when repository fails", func(t *testing.T) {
		t.Parallel()
		mockRepo := mocks.NewMockTasklistMembersRepository(t)
		service := services.NewTasklistMembersService(mockRepo)

		repoError := errors.New("database error")
		mockRepo.EXPECT().RemoveMembersFromList(mock.Anything, listID, userIDs).Return(repoError).Once()

		err := service.RemoveUsersFromList(context.Background(), listID, userIDs)

		assert.ErrorIs(t, err, repoError)
	})
}

func TestTasklistMembersService_RemoveUserFromList(t *testing.T) {
	t.Parallel()
	const (
		listID = "list-1"
		userID = "user-1"
	)

	t.Run("should remove single user from list successfully", func(t *testing.T) {
		t.Parallel()
		mockRepo := mocks.NewMockTasklistMembersRepository(t)
		service := services.NewTasklistMembersService(mockRepo)

		mockRepo.EXPECT().RemoveMembersFromList(mock.Anything, listID, []string{userID}).Return(nil).Once()

		err := service.RemoveUserFromList(context.Background(), listID, userID)

		assert.NoError(t, err)
	})

	t.Run("should return error for empty list ID", func(t *testing.T) {
		t.Parallel()
		mockRepo := mocks.NewMockTasklistMembersRepository(t)
		service := services.NewTasklistMembersService(mockRepo)

		err := service.RemoveUserFromList(context.Background(), "", userID)

		assert.Error(t, err)
		mockRepo.AssertNotCalled(t, "RemoveMembersFromList")
	})

	t.Run("should return error for empty user ID", func(t *testing.T) {
		t.Parallel()
		mockRepo := mocks.NewMockTasklistMembersRepository(t)
		service := services.NewTasklistMembersService(mockRepo)

		err := service.RemoveUserFromList(context.Background(), listID, "")

		assert.Error(t, err)
		mockRepo.AssertNotCalled(t, "RemoveMembersFromList")
	})
}

func TestTasklistMembersService_GetListMembers(t *testing.T) {
	t.Parallel()
	const listID = "list-1"

	t.Run("should get list members successfully", func(t *testing.T) {
		t.Parallel()
		mockRepo := mocks.NewMockTasklistMembersRepository(t)
		service := services.NewTasklistMembersService(mockRepo)

		expectedUsers := []*models.User{{ID: "user-1"}, {ID: "user-2"}}
		repoReturn := map[string][]*models.User{listID: expectedUsers}
		mockRepo.EXPECT().GetMembersGroupedByListId(mock.Anything, []string{listID}).Return(repoReturn, nil).Once()

		users, err := service.GetListMembers(context.Background(), listID)

		if assert.NoError(t, err) {
			assert.Equal(t, expectedUsers, users)
		}
	})

	t.Run("should return error for empty list ID", func(t *testing.T) {
		t.Parallel()
		mockRepo := mocks.NewMockTasklistMembersRepository(t)
		service := services.NewTasklistMembersService(mockRepo)

		users, err := service.GetListMembers(context.Background(), "")

		assert.Error(t, err)
		assert.Nil(t, users)
		mockRepo.AssertNotCalled(t, "GetMembersGroupedByListId")
	})

	t.Run("should return error when repository fails", func(t *testing.T) {
		t.Parallel()
		mockRepo := mocks.NewMockTasklistMembersRepository(t)
		service := services.NewTasklistMembersService(mockRepo)

		repoError := errors.New("database error")
		mockRepo.EXPECT().GetMembersGroupedByListId(mock.Anything, []string{listID}).Return(nil, repoError).Once()

		users, err := service.GetListMembers(context.Background(), listID)

		assert.ErrorIs(t, err, repoError)
		assert.Nil(t, users)
	})
}

func TestTasklistMembersService_GetListsGroupedByMemberId(t *testing.T) {
	t.Parallel()
	userIDs := []string{"user-1", "user-2"}

	t.Run("should get lists grouped by member ID successfully", func(t *testing.T) {
		t.Parallel()
		mockRepo := mocks.NewMockTasklistMembersRepository(t)
		service := services.NewTasklistMembersService(mockRepo)

		expectedLists := map[string][]*models.TaskList{
			"user-1": {{ID: "list-1"}},
			"user-2": {{ID: "list-2"}},
		}
		mockRepo.EXPECT().GetListsGroupedByMemberId(mock.Anything, userIDs).Return(expectedLists, nil).Once()

		lists, err := service.GetListsGroupedByMemberId(context.Background(), userIDs)

		if assert.NoError(t, err) {
			assert.Equal(t, expectedLists, lists)
		}
	})

	t.Run("should return error for nil user IDs", func(t *testing.T) {
		t.Parallel()
		mockRepo := mocks.NewMockTasklistMembersRepository(t)
		service := services.NewTasklistMembersService(mockRepo)

		lists, err := service.GetListsGroupedByMemberId(context.Background(), nil)

		assert.Error(t, err)
		assert.Nil(t, lists)
		mockRepo.AssertNotCalled(t, "GetListsGroupedByMemberId")
	})

	t.Run("should return empty map for empty user IDs", func(t *testing.T) {
		t.Parallel()
		mockRepo := mocks.NewMockTasklistMembersRepository(t)
		service := services.NewTasklistMembersService(mockRepo)

		lists, err := service.GetListsGroupedByMemberId(context.Background(), []string{})

		if assert.NoError(t, err) {
			assert.Empty(t, lists)
		}
		mockRepo.AssertNotCalled(t, "GetListsGroupedByMemberId")
	})

	t.Run("should return error when repository fails", func(t *testing.T) {
		t.Parallel()
		mockRepo := mocks.NewMockTasklistMembersRepository(t)
		service := services.NewTasklistMembersService(mockRepo)

		repoError := errors.New("database error")
		mockRepo.EXPECT().GetListsGroupedByMemberId(mock.Anything, userIDs).Return(nil, repoError).Once()

		lists, err := service.GetListsGroupedByMemberId(context.Background(), userIDs)

		assert.ErrorIs(t, err, repoError)
		assert.Nil(t, lists)
	})
}

func TestTasklistMembersService_GetUsersGroupedByListId(t *testing.T) {
	t.Parallel()
	listIDs := []string{"list-1", "list-2"}

	t.Run("should get users grouped by list ID successfully", func(t *testing.T) {
		t.Parallel()
		mockRepo := mocks.NewMockTasklistMembersRepository(t)
		service := services.NewTasklistMembersService(mockRepo)

		expectedUsers := map[string][]*models.User{
			"list-1": {{ID: "user-1"}},
			"list-2": {{ID: "user-2"}},
		}
		mockRepo.EXPECT().GetMembersGroupedByListId(mock.Anything, listIDs).Return(expectedUsers, nil).Once()

		users, err := service.GetUsersGroupedByListId(context.Background(), listIDs)

		if assert.NoError(t, err) {
			assert.Equal(t, expectedUsers, users)
		}
	})

	t.Run("should return error for nil list IDs", func(t *testing.T) {
		t.Parallel()
		mockRepo := mocks.NewMockTasklistMembersRepository(t)
		service := services.NewTasklistMembersService(mockRepo)

		users, err := service.GetUsersGroupedByListId(context.Background(), nil)

		assert.Error(t, err)
		assert.Nil(t, users)
		mockRepo.AssertNotCalled(t, "GetMembersGroupedByListId")
	})

	t.Run("should return empty map for empty list IDs", func(t *testing.T) {
		t.Parallel()
		mockRepo := mocks.NewMockTasklistMembersRepository(t)
		service := services.NewTasklistMembersService(mockRepo)

		users, err := service.GetUsersGroupedByListId(context.Background(), []string{})

		if assert.NoError(t, err) {
			assert.Empty(t, users)
		}
		mockRepo.AssertNotCalled(t, "GetMembersGroupedByListId")
	})

	t.Run("should return error when repository fails", func(t *testing.T) {
		t.Parallel()
		mockRepo := mocks.NewMockTasklistMembersRepository(t)
		service := services.NewTasklistMembersService(mockRepo)

		repoError := errors.New("database error")
		mockRepo.EXPECT().GetMembersGroupedByListId(mock.Anything, listIDs).Return(nil, repoError).Once()

		users, err := service.GetUsersGroupedByListId(context.Background(), listIDs)

		assert.ErrorIs(t, err, repoError)
		assert.Nil(t, users)
	})
}
