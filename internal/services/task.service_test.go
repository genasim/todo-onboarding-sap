package services_test

import (
	"errors"
	"testing"
	"todo-sap-onboarding/internal/mocks"
	"todo-sap-onboarding/internal/models"
	"todo-sap-onboarding/internal/services"

	"github.com/stretchr/testify/assert"
)

func TestTaskService_CreateTask(t *testing.T) {
	t.Parallel()
	t.Run("should create task successfully", func(t *testing.T) {
		t.Parallel()
		mockRepo := mocks.NewTaskRepository(t)
		defer mockRepo.AssertExpectations(t)
		taskService := services.NewTaskService(mockRepo)

		title, listID, creatorID, description := "New Task", "list-1", "user-1", "A description"
		dto := *models.NewTaskDto(listID, creatorID, title, description, false)
		expectedTask := &models.Task{ID: "task-1", Title: title, ListID: listID, CreatorID: creatorID, Description: description}

		mockRepo.On("Create", t.Context(), dto).Return(expectedTask, nil).Once()

		createdTask, err := taskService.CreateTask(t.Context(), title, listID, creatorID, description)

		if assert.NoError(t, err) {
			assert.Equal(t, expectedTask, createdTask)
		}
	})

	invalidInputTests := []struct {
		name                     string
		title, creatorId, listId string
	}{
		{
			name:  "should return error for empty title",
			title: "", creatorId: "user-1", listId: "list-1",
		},
		{
			name:  "should return error for empty ownerId",
			title: "title", creatorId: "", listId: "list-1",
		},
		{
			name:  "should return error for empty description",
			title: "title", creatorId: "user-1", listId: "",
		},
	}

	for _, tt := range invalidInputTests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			mockRepo := mocks.NewTaskRepository(t)
			defer mockRepo.AssertExpectations(t)
			taskService := services.NewTaskService(mockRepo)

			createdTask, err := taskService.CreateTask(t.Context(), tt.title, tt.listId, tt.creatorId, "desc")

			assert.Error(t, err)
			assert.Nil(t, createdTask)
			mockRepo.AssertNotCalled(t, "Create")
		})
	}

	t.Run("should return error when repository fails", func(t *testing.T) {
		t.Parallel()
		mockRepo := mocks.NewTaskRepository(t)
		defer mockRepo.AssertExpectations(t)
		taskService := services.NewTaskService(mockRepo)

		title, listID, creatorID, description := "New Task", "list-1", "user-1", "A description"
		dto := *models.NewTaskDto(listID, creatorID, title, description, false)
		repoError := errors.New("database error")

		mockRepo.On("Create", t.Context(), dto).Return(nil, repoError).Once()

		createdTask, err := taskService.CreateTask(t.Context(), title, listID, creatorID, description)

		assert.ErrorIs(t, err, repoError)
		assert.Nil(t, createdTask)
	})
}

func TestTaskService_GetTask(t *testing.T) {
	t.Parallel()
	t.Run("should get task successfully", func(t *testing.T) {
		t.Parallel()
		mockRepo := mocks.NewTaskRepository(t)
		defer mockRepo.AssertExpectations(t)
		taskService := services.NewTaskService(mockRepo)

		taskID := "task-123"
		expectedTask := &models.Task{ID: taskID, Title: "Test Task"}

		mockRepo.On("FetchByID", t.Context(), taskID).Return(expectedTask, nil).Once()

		task, err := taskService.GetTask(t.Context(), taskID)

		if assert.NoError(t, err) {
			assert.Equal(t, expectedTask, task)
		}
	})

	t.Run("should return error for empty task ID", func(t *testing.T) {
		t.Parallel()
		mockRepo := mocks.NewTaskRepository(t)
		defer mockRepo.AssertExpectations(t)
		taskService := services.NewTaskService(mockRepo)

		task, err := taskService.GetTask(t.Context(), "")

		assert.Error(t, err)
		assert.Nil(t, task)
		mockRepo.AssertNotCalled(t, "FetchByID")
	})
}

func TestTaskService_UpdateTask(t *testing.T) {
	t.Parallel()
	t.Run("should update task successfully", func(t *testing.T) {
		t.Parallel()
		mockRepo := mocks.NewTaskRepository(t)
		defer mockRepo.AssertExpectations(t)
		taskService := services.NewTaskService(mockRepo)

		taskToUpdate := &models.Task{ID: "task-123", Title: "Updated Title"}

		mockRepo.On("Update", t.Context(), taskToUpdate).Return(nil).Once()

		err := taskService.UpdateTask(t.Context(), taskToUpdate)

		assert.NoError(t, err)
	})

	t.Run("should return error for nil task", func(t *testing.T) {
		t.Parallel()
		mockRepo := mocks.NewTaskRepository(t)
		defer mockRepo.AssertExpectations(t)
		taskService := services.NewTaskService(mockRepo)

		err := taskService.UpdateTask(t.Context(), nil)

		assert.Error(t, err)
		mockRepo.AssertNotCalled(t, "Update")
	})
}

func TestTaskService_DeleteTask(t *testing.T) {
	t.Parallel()
	t.Run("should delete task successfully", func(t *testing.T) {
		t.Parallel()
		mockRepo := mocks.NewTaskRepository(t)
		defer mockRepo.AssertExpectations(t)
		taskService := services.NewTaskService(mockRepo)

		taskID := "task-123"

		mockRepo.On("Delete", t.Context(), taskID).Return(taskID, nil).Once()

		deletedID, err := taskService.DeleteTask(t.Context(), taskID)

		if assert.NoError(t, err) {
			assert.Equal(t, taskID, deletedID)
		}
	})

	t.Run("should return error for empty task ID", func(t *testing.T) {
		t.Parallel()
		mockRepo := mocks.NewTaskRepository(t)
		defer mockRepo.AssertExpectations(t)
		taskService := services.NewTaskService(mockRepo)

		deletedID, err := taskService.DeleteTask(t.Context(), "")

		assert.Error(t, err)
		assert.Empty(t, deletedID)
		mockRepo.AssertNotCalled(t, "Delete")
	})
}

func TestTaskService_GetTasks(t *testing.T) {
	t.Parallel()
	t.Run("should get all tasks successfully", func(t *testing.T) {
		t.Parallel()
		mockRepo := mocks.NewTaskRepository(t)
		defer mockRepo.AssertExpectations(t)
		taskService := services.NewTaskService(mockRepo)

		expectedTasks := []models.Task{{ID: "task-1"}, {ID: "task-2"}}

		mockRepo.On("FetchAll", t.Context()).Return(expectedTasks, nil).Once()

		tasks, err := taskService.GetTasks(t.Context())

		if assert.NoError(t, err) {
			assert.Equal(t, expectedTasks, tasks)
		}
	})
}

func TestTaskService_GetTasksForList(t *testing.T) {
	t.Parallel()
	t.Run("should get tasks for list successfully", func(t *testing.T) {
		t.Parallel()
		mockRepo := mocks.NewTaskRepository(t)
		defer mockRepo.AssertExpectations(t)
		taskService := services.NewTaskService(mockRepo)

		listID := "list-123"
		expectedTasks := []models.Task{{ID: "task-1", ListID: listID}, {ID: "task-2", ListID: listID}}

		mockRepo.On("FetchAllTasksForList", t.Context(), listID).Return(expectedTasks, nil).Once()

		tasks, err := taskService.GetTasksForList(t.Context(), listID)

		if assert.NoError(t, err) {
			assert.Equal(t, expectedTasks, tasks)
		}
	})

	t.Run("should return error for empty list ID", func(t *testing.T) {
		t.Parallel()
		mockRepo := mocks.NewTaskRepository(t)
		defer mockRepo.AssertExpectations(t)
		taskService := services.NewTaskService(mockRepo)

		tasks, err := taskService.GetTasksForList(t.Context(), "")

		assert.Error(t, err)
		assert.Nil(t, tasks)
		mockRepo.AssertNotCalled(t, "FetchAllTasksForList")
	})
}

func TestTaskService_GetTasksForUser(t *testing.T) {
	t.Parallel()
	t.Run("should get tasks for user successfully", func(t *testing.T) {
		t.Parallel()
		mockRepo := mocks.NewTaskRepository(t)
		defer mockRepo.AssertExpectations(t)
		taskService := services.NewTaskService(mockRepo)

		userID := "user-123"
		expectedTasks := []models.Task{{ID: "task-1", CreatorID: userID}, {ID: "task-2", CreatorID: userID}}

		mockRepo.On("FetchAllTasksForUser", t.Context(), userID).Return(expectedTasks, nil).Once()

		tasks, err := taskService.GetTasksForUser(t.Context(), userID)

		if assert.NoError(t, err) {
			assert.Equal(t, expectedTasks, tasks)
		}
	})

	t.Run("should return error for empty user ID", func(t *testing.T) {
		t.Parallel()
		mockRepo := mocks.NewTaskRepository(t)
		defer mockRepo.AssertExpectations(t)
		taskService := services.NewTaskService(mockRepo)

		tasks, err := taskService.GetTasksForUser(t.Context(), "")

		assert.Error(t, err)
		assert.Nil(t, tasks)
		mockRepo.AssertNotCalled(t, "FetchAllTasksForUser")
	})
}
