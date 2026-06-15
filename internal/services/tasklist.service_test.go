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

func TestTaskListService_CreateList(t *testing.T) {
	t.Parallel()
	t.Run("should create list successfully", func(t *testing.T) {
		t.Parallel()
		mockRepo := mocks.NewMockTasklistRepository(t)
		service := services.NewTaskListService(mockRepo)

		const title, description, ownerID = "My List", "My Description", "user-1"
		dto := *models.NewTaskListDto(title, description, ownerID)
		expectedList := &models.TaskList{ID: "list-1", Title: title, Description: description, OwnerID: ownerID}
		mockRepo.EXPECT().Create(mock.Anything, dto).Return(expectedList, nil).Once()

		createdList, err := service.CreateList(context.Background(), title, description, ownerID)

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
			mockRepo := mocks.NewMockTasklistRepository(t)
			service := services.NewTaskListService(mockRepo)

			createdList, err := service.CreateList(context.Background(), tt.title, "desc", tt.ownerId)

			assert.Error(t, err)
			assert.Nil(t, createdList)
		})
	}
}

func TestTaskListService_GetList(t *testing.T) {
	t.Parallel()
	t.Run("should get list successfully", func(t *testing.T) {
		t.Parallel()
		mockRepo := mocks.NewMockTasklistRepository(t)
		service := services.NewTaskListService(mockRepo)

		const listID = "list-123"
		expectedList := &models.TaskList{ID: listID, Title: "Test List"}
		mockRepo.EXPECT().FetchByID(mock.Anything, listID).Return(expectedList, nil).Once()

		list, err := service.GetList(context.Background(), listID)

		if assert.NoError(t, err) {
			assert.Equal(t, expectedList, list)
		}
	})

	t.Run("should return error for empty list ID", func(t *testing.T) {
		t.Parallel()
		mockRepo := mocks.NewMockTasklistRepository(t)
		service := services.NewTaskListService(mockRepo)

		list, err := service.GetList(context.Background(), "")

		assert.Error(t, err)
		assert.Nil(t, list)
	})
}

func TestTaskListService_GetLists(t *testing.T) {
	t.Parallel()
	t.Run("should get all lists successfully", func(t *testing.T) {
		t.Parallel()
		mockRepo := mocks.NewMockTasklistRepository(t)
		service := services.NewTaskListService(mockRepo)

		expectedLists := []*models.TaskList{{ID: "list-1"}, {ID: "list-2"}}
		mockRepo.EXPECT().FetchAll(mock.Anything).Return(expectedLists, nil).Once()
		lists, err := service.GetLists(context.Background())

		if assert.NoError(t, err) {
			assert.Equal(t, expectedLists, lists)
		}
	})

	t.Run("should return error when repository fails", func(t *testing.T) {
		t.Parallel()
		mockRepo := mocks.NewMockTasklistRepository(t)
		service := services.NewTaskListService(mockRepo)

		mockRepo.EXPECT().FetchAll(mock.Anything).Return(nil, errors.New("failed to fetch task lists"))
		lists, err := service.GetLists(context.Background())

		assert.Error(t, err)
		assert.Nil(t, lists)
	})
}

func TestTaskListService_DeleteList(t *testing.T) {
	t.Parallel()
	t.Run("should delete list successfully", func(t *testing.T) {
		t.Parallel()
		mockRepo := mocks.NewMockTasklistRepository(t)
		service := services.NewTaskListService(mockRepo)

		const listID = "list-123"
		mockRepo.EXPECT().Delete(mock.Anything, listID).Return(listID, nil).Once()
		deletedID, err := service.DeleteList(context.Background(), listID)

		if assert.NoError(t, err) {
			assert.Equal(t, listID, deletedID)
		}
	})

	t.Run("should return error for empty list ID", func(t *testing.T) {
		t.Parallel()
		mockRepo := mocks.NewMockTasklistRepository(t)
		service := services.NewTaskListService(mockRepo)

		deletedID, err := service.DeleteList(context.Background(), "")

		assert.Error(t, err)
		assert.Empty(t, deletedID)
	})
}

func TestTaskListService_GetListsBulkedByIDs(t *testing.T) {
	t.Parallel()
	t.Run("should get lists successfully", func(t *testing.T) {
		t.Parallel()
		mockRepo := mocks.NewMockTasklistRepository(t)
		service := services.NewTaskListService(mockRepo)

		listIDs := []string{"list-1", "list-2"}
		expectedLists := []*models.TaskList{{ID: "list-1"}, {ID: "list-2"}}
		mockRepo.EXPECT().FetchByIDsBulk(mock.Anything, listIDs).Return(expectedLists, nil).Once()

		lists, err := service.GetListsBulkedByIDs(context.Background(), listIDs)

		if assert.NoError(t, err) {
			assert.Equal(t, expectedLists, lists)
		}
	})

	t.Run("should return empty slice for empty list IDs", func(t *testing.T) {
		t.Parallel()
		mockRepo := mocks.NewMockTasklistRepository(t)
		service := services.NewTaskListService(mockRepo)

		lists, err := service.GetListsBulkedByIDs(context.Background(), []string{})

		if assert.NoError(t, err) {
			assert.Empty(t, lists)
		}
	})
}

func TestTaskListService_GetListsByOwner(t *testing.T) {
	t.Parallel()
	t.Run("should get lists successfully", func(t *testing.T) {
		t.Parallel()
		mockRepo := mocks.NewMockTasklistRepository(t)
		service := services.NewTaskListService(mockRepo)

		const ownerID = "user-1"
		expectedLists := []*models.TaskList{{ID: "list-1", OwnerID: ownerID}}
		mockRepo.EXPECT().FetchByOwner(mock.Anything, ownerID).Return(expectedLists, nil).Once()

		lists, err := service.GetListsByOwner(context.Background(), ownerID)

		if assert.NoError(t, err) {
			assert.Equal(t, expectedLists, lists)
		}
	})

	t.Run("should return error for empty owner ID", func(t *testing.T) {
		t.Parallel()
		mockRepo := mocks.NewMockTasklistRepository(t)
		service := services.NewTaskListService(mockRepo)

		lists, err := service.GetListsByOwner(context.Background(), "")

		assert.Error(t, err)
		assert.Nil(t, lists)
	})
}
