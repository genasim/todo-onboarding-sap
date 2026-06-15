package services_test

import (
	"errors"
	"testing"
	"todo-sap-onboarding/internal/mocks"
	"todo-sap-onboarding/internal/models"
	"todo-sap-onboarding/internal/services"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestTaskService_CreateTask(t *testing.T) {
	t.Parallel()
	t.Run("should create task successfully", func(t *testing.T) {
		t.Parallel()
		mockRepo := mocks.NewMockTaskRepository(t)
		taskService := services.NewTaskService(mockRepo)

		title, listID, creatorID, description := "New Task", "list-1", "user-1", "A description"
		dto := *models.NewTaskDto(listID, creatorID, title, description, false)
		expectedTask := &models.Task{ID: "task-1", Title: title, ListID: listID, CreatorID: creatorID, Description: description}

		mockRepo.EXPECT().Create(mock.Anything, dto).Return(expectedTask, nil).Once()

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
			name:      "should return error for empty title",
			title:     "",
			creatorId: "user-1",
			listId:    "list-1",
		},
		{
			name:      "should return error for empty ownerId",
			title:     "title",
			creatorId: "",
			listId:    "list-1",
		},
		{
			name:      "should return error for empty description",
			title:     "title",
			creatorId: "user-1",
			listId:    "",
		},
	}

	for _, tt := range invalidInputTests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			mockRepo := mocks.NewMockTaskRepository(t)
			taskService := services.NewTaskService(mockRepo)

			createdTask, err := taskService.CreateTask(t.Context(), tt.title, tt.listId, tt.creatorId, "desc")

			assert.Error(t, err)
			assert.Nil(t, createdTask)
		})
	}

	t.Run("should return error when repository fails", func(t *testing.T) {
		t.Parallel()
		mockRepo := mocks.NewMockTaskRepository(t)
		taskService := services.NewTaskService(mockRepo)

		title, listID, creatorID, description := "New Task", "list-1", "user-1", "A description"
		dto := *models.NewTaskDto(listID, creatorID, title, description, false)
		repoError := errors.New("database error")

		mockRepo.EXPECT().Create(mock.Anything, dto).Return(nil, repoError).Once()

		createdTask, err := taskService.CreateTask(t.Context(), title, listID, creatorID, description)

		assert.ErrorIs(t, err, repoError)
		assert.Nil(t, createdTask)
	})
}

func TestTaskService_GetTask(t *testing.T) {
	t.Parallel()
	t.Run("should get task successfully", func(t *testing.T) {
		t.Parallel()
		mockRepo := mocks.NewMockTaskRepository(t)
		taskService := services.NewTaskService(mockRepo)

		taskID := "task-123"
		expectedTask := &models.Task{ID: taskID, Title: "Test Task"}

		mockRepo.EXPECT().FetchByID(mock.Anything, taskID).Return(expectedTask, nil).Once()

		task, err := taskService.GetTask(t.Context(), taskID)

		if assert.NoError(t, err) {
			assert.Equal(t, expectedTask, task)
		}
	})

	t.Run("should return error for empty task ID", func(t *testing.T) {
		t.Parallel()
		mockRepo := mocks.NewMockTaskRepository(t)
		taskService := services.NewTaskService(mockRepo)

		task, err := taskService.GetTask(t.Context(), "")

		assert.Error(t, err)
		assert.Nil(t, task)
	})
}

func TestTaskService_UpdateTask(t *testing.T) {
	t.Parallel()
	t.Run("should update task successfully", func(t *testing.T) {
		t.Parallel()
		mockRepo := mocks.NewMockTaskRepository(t)
		taskService := services.NewTaskService(mockRepo)

		taskToUpdate := &models.Task{ID: "task-123", Title: "Updated Title"}

		mockRepo.EXPECT().Update(mock.Anything, taskToUpdate).Return(nil).Once()

		err := taskService.UpdateTask(t.Context(), taskToUpdate)

		assert.NoError(t, err)
	})

	t.Run("should return error for nil task", func(t *testing.T) {
		t.Parallel()
		mockRepo := mocks.NewMockTaskRepository(t)
		taskService := services.NewTaskService(mockRepo)

		err := taskService.UpdateTask(t.Context(), nil)

		assert.Error(t, err)
	})
}

func TestTaskService_DeleteTask(t *testing.T) {
	t.Parallel()
	t.Run("should delete task successfully", func(t *testing.T) {
		t.Parallel()
		mockRepo := mocks.NewMockTaskRepository(t)
		taskService := services.NewTaskService(mockRepo)

		taskID := "task-123"

		mockRepo.EXPECT().Delete(mock.Anything, taskID).Return(taskID, nil).Once()

		deletedID, err := taskService.DeleteTask(t.Context(), taskID)

		if assert.NoError(t, err) {
			assert.Equal(t, taskID, deletedID)
		}
	})

	t.Run("should return error for empty task ID", func(t *testing.T) {
		t.Parallel()
		mockRepo := mocks.NewMockTaskRepository(t)
		taskService := services.NewTaskService(mockRepo)

		deletedID, err := taskService.DeleteTask(t.Context(), "")

		assert.Error(t, err)
		assert.Empty(t, deletedID)
	})
}

func TestTaskService_GetTasks(t *testing.T) {
	t.Parallel()
	t.Run("should get all tasks successfully", func(t *testing.T) {
		t.Parallel()
		mockRepo := mocks.NewMockTaskRepository(t)
		taskService := services.NewTaskService(mockRepo)

		expectedTasks := []*models.Task{{ID: "task-1"}, {ID: "task-2"}}

		mockRepo.EXPECT().FetchAll(mock.Anything).Return(expectedTasks, nil).Once()

		tasks, err := taskService.GetTasks(t.Context())

		if assert.NoError(t, err) {
			assert.Equal(t, expectedTasks, tasks)
		}
	})
}

func TestTaskService_GetTasksBulkedByIDs(t *testing.T) {
	t.Parallel()
	t.Run("should get tasks successfully", func(t *testing.T) {
		t.Parallel()
		mockRepo := mocks.NewMockTaskRepository(t)
		service := services.NewTaskService(mockRepo)

		taskIDs := []string{"task-1", "task-2"}
		expectedTasks := []*models.Task{{ID: "task-1"}, {ID: "task-2"}}
		mockRepo.EXPECT().FetchByIDsBulk(mock.Anything, taskIDs).Return(expectedTasks, nil).Once()

		tasks, err := service.GetTasksBulkedByIDs(t.Context(), taskIDs)

		if assert.NoError(t, err) {
			assert.Equal(t, expectedTasks, tasks)
		}
	})

	t.Run("should return empty slice for empty task IDs", func(t *testing.T) {
		t.Parallel()
		mockRepo := mocks.NewMockTaskRepository(t)
		service := services.NewTaskService(mockRepo)

		tasks, err := service.GetTasksBulkedByIDs(t.Context(), []string{})

		if assert.NoError(t, err) {
			assert.Empty(t, tasks)
		}
	})
}

func TestTaskService_GetTasksGroupedByListId(t *testing.T) {
	t.Parallel()
	t.Run("should get tasks successfully", func(t *testing.T) {
		t.Parallel()
		mockRepo := mocks.NewMockTaskRepository(t)
		service := services.NewTaskService(mockRepo)

		listIDs := []string{"list-1", "list-2"}
		expectedTasks := map[string][]*models.Task{
			"list-1": {{ID: "task-1"}},
			"list-2": {{ID: "task-2"}},
		}
		mockRepo.EXPECT().FetchTasksGroupedByListId(mock.Anything, listIDs).Return(expectedTasks, nil).Once()

		tasks, err := service.GetTasksGroupedByListId(t.Context(), listIDs)

		if assert.NoError(t, err) {
			assert.Equal(t, expectedTasks, tasks)
		}
	})

	t.Run("should return empty map for empty list IDs", func(t *testing.T) {
		t.Parallel()
		mockRepo := mocks.NewMockTaskRepository(t)
		service := services.NewTaskService(mockRepo)

		tasks, err := service.GetTasksGroupedByListId(t.Context(), []string{})

		if assert.NoError(t, err) {
			assert.Empty(t, tasks)
		}
	})
}

func TestTaskService_GetTasksGroupedByCreatorId(t *testing.T) {
	t.Parallel()
	t.Run("should get tasks successfully", func(t *testing.T) {
		t.Parallel()
		mockRepo := mocks.NewMockTaskRepository(t)
		service := services.NewTaskService(mockRepo)

		userIDs := []string{"user-1", "user-2"}
		expectedTasks := map[string][]*models.Task{
			"user-1": {{ID: "task-1"}},
			"user-2": {{ID: "task-2"}},
		}
		mockRepo.EXPECT().FetchTasksGroupedByCreatorId(mock.Anything, userIDs).Return(expectedTasks, nil).Once()

		tasks, err := service.GetTasksGroupedByCreatorId(t.Context(), userIDs)

		if assert.NoError(t, err) {
			assert.Equal(t, expectedTasks, tasks)
		}
	})

	t.Run("should return empty map for empty user IDs", func(t *testing.T) {
		t.Parallel()
		mockRepo := mocks.NewMockTaskRepository(t)
		service := services.NewTaskService(mockRepo)

		tasks, err := service.GetTasksGroupedByCreatorId(t.Context(), []string{})

		if assert.NoError(t, err) {
			assert.Empty(t, tasks)
		}
	})
}
