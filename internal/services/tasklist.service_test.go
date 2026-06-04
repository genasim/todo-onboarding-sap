package services_test

import (
	"errors"
	"testing"
	"todo-sap-onboarding/internal/mocks"
	"todo-sap-onboarding/internal/models"
	"todo-sap-onboarding/internal/services"

	"github.com/stretchr/testify/assert"
)

func TestTaskListService_CreateList(t *testing.T) {
	t.Parallel()
	t.Run("should create list successfully", func(t *testing.T) {
		t.Parallel()
		mockRepo := mocks.NewTasklistRepository(t)
		defer mockRepo.AssertExpectations(t)
		service := services.NewTaskListService(mockRepo)

		const title, description, ownerID = "My List", "My Description", "user-1"
		dto := *models.NewTaskListDto(title, description, ownerID)
		expectedList := &models.TaskList{ID: "list-1", Title: title, Description: description, OwnerID: ownerID}
		mockRepo.On("Create", t.Context(), dto).Return(expectedList, nil).Once()

		createdList, err := service.CreateList(t.Context(), title, description, ownerID)

		if assert.NoError(t, err) {
			assert.Equal(t, expectedList, createdList)
		}
	})

	invalidInputTests := []struct {
		name           string
		title, ownerId string
	}{
		{
			name:  "should return error for empty title",
			title: "", ownerId: "user-1",
		},
		{
			name:  "should return error for empty ownerId",
			title: "title", ownerId: "",
		},
	}

	for _, tt := range invalidInputTests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			mockRepo := mocks.NewTasklistRepository(t)
			defer mockRepo.AssertExpectations(t)
			service := services.NewTaskListService(mockRepo)

			createdList, err := service.CreateList(t.Context(), tt.title, "desc", tt.ownerId)

			assert.Error(t, err)
			assert.Nil(t, createdList)
			mockRepo.AssertNotCalled(t, "Create")
		})
	}
}

func TestTaskListService_GetList(t *testing.T) {
	t.Parallel()
	t.Run("should get list successfully", func(t *testing.T) {
		t.Parallel()
		mockRepo := mocks.NewTasklistRepository(t)
		defer mockRepo.AssertExpectations(t)
		service := services.NewTaskListService(mockRepo)

		const listID = "list-123"
		expectedList := &models.TaskList{ID: listID, Title: "Test List"}
		mockRepo.On("FetchByID", t.Context(), listID).Return(expectedList, nil).Once()

		list, err := service.GetList(t.Context(), listID)

		if assert.NoError(t, err) {
			assert.Equal(t, expectedList, list)
		}
	})

	t.Run("should return error for empty list ID", func(t *testing.T) {
		t.Parallel()
		mockRepo := mocks.NewTasklistRepository(t)
		defer mockRepo.AssertExpectations(t)
		service := services.NewTaskListService(mockRepo)

		list, err := service.GetList(t.Context(), "")

		assert.Error(t, err)
		assert.Nil(t, list)
		mockRepo.AssertNotCalled(t, "FetchByID")
	})
}

func TestTaskListService_GetLists(t *testing.T) {
	t.Parallel()
	t.Run("should get all lists successfully", func(t *testing.T) {
		t.Parallel()
		mockRepo := mocks.NewTasklistRepository(t)
		defer mockRepo.AssertExpectations(t)
		service := services.NewTaskListService(mockRepo)

		expectedLists := []models.TaskList{{ID: "list-1"}, {ID: "list-2"}}
		mockRepo.On("FetchAll", t.Context()).Return(expectedLists, nil).Once()
		lists, err := service.GetLists(t.Context())

		if assert.NoError(t, err) {
			assert.Equal(t, expectedLists, lists)
		}
	})

	t.Run("should return error when repository fails", func(t *testing.T) {
		t.Parallel()
		mockRepo := mocks.NewTasklistRepository(t)
		defer mockRepo.AssertExpectations(t)
		service := services.NewTaskListService(mockRepo)

		mockRepo.On("FetchAll", t.Context()).Return(nil, errors.New("failed to fetch task lists"))
		lists, err := service.GetLists(t.Context())

		assert.Error(t, err)
		assert.Nil(t, lists)
	})
}

func TestTaskListService_DeleteList(t *testing.T) {
	t.Parallel()
	t.Run("should delete list successfully", func(t *testing.T) {
		t.Parallel()
		mockRepo := mocks.NewTasklistRepository(t)
		defer mockRepo.AssertExpectations(t)
		service := services.NewTaskListService(mockRepo)

		const listID = "list-123"
		mockRepo.On("Delete", t.Context(), listID).Return(listID, nil).Once()
		deletedID, err := service.DeleteList(t.Context(), listID)

		if assert.NoError(t, err) {
			assert.Equal(t, listID, deletedID)
		}
	})

	t.Run("should return error for empty list ID", func(t *testing.T) {
		t.Parallel()
		mockRepo := mocks.NewTasklistRepository(t)
		defer mockRepo.AssertExpectations(t)
		service := services.NewTaskListService(mockRepo)

		deletedID, err := service.DeleteList(t.Context(), "")

		assert.Error(t, err)
		assert.Empty(t, deletedID)
		mockRepo.AssertNotCalled(t, "Delete")
	})
}

func TestTaskListService_AddMember(t *testing.T) {
	t.Parallel()
	t.Run("should add member successfully", func(t *testing.T) {
		t.Parallel()
		mockRepo := mocks.NewTasklistRepository(t)
		defer mockRepo.AssertExpectations(t)
		service := services.NewTaskListService(mockRepo)

		const listID, userID = "list-123", "user-456"
		mockRepo.On("AddUserToList", t.Context(), listID, userID).Return(nil).Once()
		err := service.AddMember(t.Context(), listID, userID)

		assert.NoError(t, err)
	})

	invalidInputTests := []struct {
		name           string
		listId, userId string
	}{
		{
			name:   "should return error for empty listId",
			listId: "", userId: "user-1",
		},
		{
			name:   "should return error for empty userId",
			listId: "title", userId: "",
		},
	}

	for _, tt := range invalidInputTests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			mockRepo := mocks.NewTasklistRepository(t)
			defer mockRepo.AssertExpectations(t)
			service := services.NewTaskListService(mockRepo)

			err := service.AddMember(t.Context(), tt.listId, tt.userId)

			assert.Error(t, err)
			mockRepo.AssertNotCalled(t, "AddUserToList")
		})
	}
}

func TestTaskListService_RemoveMember(t *testing.T) {
	t.Parallel()
	t.Run("should remove member successfully", func(t *testing.T) {
		t.Parallel()
		mockRepo := mocks.NewTasklistRepository(t)
		defer mockRepo.AssertExpectations(t)
		service := services.NewTaskListService(mockRepo)

		const listID, userID = "list-123", "user-456"
		mockRepo.On("RemoveUserFromList", t.Context(), listID, userID).Return(nil).Once()
		err := service.RemoveMember(t.Context(), listID, userID)

		assert.NoError(t, err)
	})

	invalidInputTests := []struct {
		name           string
		listId, userId string
	}{
		{
			name:   "should return error for empty listId",
			listId: "", userId: "user-1",
		},
		{
			name:   "should return error for empty userId",
			listId: "title", userId: "",
		},
	}

	for _, tt := range invalidInputTests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			mockRepo := mocks.NewTasklistRepository(t)
			defer mockRepo.AssertExpectations(t)
			service := services.NewTaskListService(mockRepo)

			err := service.RemoveMember(t.Context(), tt.listId, tt.userId)

			assert.Error(t, err)
			mockRepo.AssertNotCalled(t, "RemoveUserFromList")
		})
	}
}

func TestTaskListService_GetListUsers(t *testing.T) {
	t.Parallel()
	t.Run("should get list users successfully", func(t *testing.T) {
		t.Parallel()
		mockRepo := mocks.NewTasklistRepository(t)
		defer mockRepo.AssertExpectations(t)
		service := services.NewTaskListService(mockRepo)

		listID := "list-123"
		expectedUsers := []models.User{{ID: "user-1"}, {ID: "user-2"}}

		mockRepo.On("GetListUsers", t.Context(), listID).Return(expectedUsers, nil).Once()

		users, err := service.GetListMembers(t.Context(), listID)

		if assert.NoError(t, err) {
			assert.Equal(t, expectedUsers, users)
		}
	})

	t.Run("should return error for empty list ID", func(t *testing.T) {
		t.Parallel()
		mockRepo := mocks.NewTasklistRepository(t)
		defer mockRepo.AssertExpectations(t)
		service := services.NewTaskListService(mockRepo)

		users, err := service.GetListMembers(t.Context(), "")

		assert.Error(t, err)
		assert.Nil(t, users)
		mockRepo.AssertNotCalled(t, "GetListUsers")
	})
}
