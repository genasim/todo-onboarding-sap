package handlers_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"todo-sap-onboarding/internal/handlers"
	"todo-sap-onboarding/internal/mocks"
	"todo-sap-onboarding/internal/models"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestTaskHandler_CreateTask(t *testing.T) {
	t.Parallel()

	const (
		listId    = "list-1"
		creatorId = "user-1"
		title     = "New Task"
		desc      = "A description"
	)

	t.Run("should create task successfully", func(t *testing.T) {
		t.Parallel()
		mockTaskService := mocks.NewTaskService(t)
		defer mockTaskService.AssertExpectations(t)

		taskHandler := handlers.NewTaskHandler(mockTaskService)

		expectedTask := &models.Task{ID: "task-1", Title: title, ListID: listId, CreatorID: creatorId, Description: desc}
		mockTaskService.On("CreateTask", mock.Anything, title, listId, creatorId, desc).Return(expectedTask, nil).Once()

		reqBody, _ := json.Marshal(handlers.CreateTaskRequest{CreatorID: creatorId, Title: title, Description: desc})
		req := httptest.NewRequest(http.MethodPost, "/api/tasklists/list-1/tasks/", bytes.NewBuffer(reqBody))
		req.SetPathValue("listId", listId)
		rr := httptest.NewRecorder()

		taskHandler.CreateTask(rr, req)

		assert.Equal(t, http.StatusCreated, rr.Code)
		var createdTask models.Task
		err := json.NewDecoder(rr.Body).Decode(&createdTask)
		if assert.NoError(t, err) {
			assert.Equal(t, *expectedTask, createdTask)
		}
	})

	t.Run("should return error on invalid payload", func(t *testing.T) {
		t.Parallel()
		mockTaskService := mocks.NewTaskService(t)
		defer mockTaskService.AssertExpectations(t)
		taskHandler := handlers.NewTaskHandler(mockTaskService)

		req := httptest.NewRequest(http.MethodPost, "/api/tasklists/list-1/tasks/", bytes.NewBufferString("invalid json"))
		req.SetPathValue("listId", listId)
		rr := httptest.NewRecorder()

		taskHandler.CreateTask(rr, req)

		assert.Equal(t, http.StatusBadRequest, rr.Code)
		mockTaskService.AssertNotCalled(t, "CreateTask")
	})

	t.Run("should return error when service fails", func(t *testing.T) {
		t.Parallel()
		mockTaskService := mocks.NewTaskService(t)
		defer mockTaskService.AssertExpectations(t)
		taskHandler := handlers.NewTaskHandler(mockTaskService)

		serviceError := errors.New("service error")
		mockTaskService.On("CreateTask", mock.Anything, title, listId, creatorId, desc).Return(nil, serviceError).Once()

		reqBody, _ := json.Marshal(handlers.CreateTaskRequest{CreatorID: creatorId, Title: title, Description: desc})
		req := httptest.NewRequest(http.MethodPost, "/api/tasklists/list-1/tasks/", bytes.NewBuffer(reqBody))
		req.SetPathValue("listId", listId)
		rr := httptest.NewRecorder()

		taskHandler.CreateTask(rr, req)

		assert.Equal(t, http.StatusInternalServerError, rr.Code)
	})
}

func TestTaskHandler_GetTask(t *testing.T) {
	t.Parallel()
	const taskId = "task-1"

	t.Run("should get task successfully", func(t *testing.T) {
		t.Parallel()
		mockTaskService := mocks.NewTaskService(t)
		defer mockTaskService.AssertExpectations(t)
		taskHandler := handlers.NewTaskHandler(mockTaskService)

		expectedTask := &models.Task{ID: taskId}
		mockTaskService.On("GetTask", mock.Anything, taskId).Return(expectedTask, nil).Once()

		req := httptest.NewRequest(http.MethodGet, "/api/tasks/task-1", nil)
		req.SetPathValue("id", taskId)
		rr := httptest.NewRecorder()

		taskHandler.GetTask(rr, req)

		assert.Equal(t, http.StatusOK, rr.Code)
		var task models.Task
		err := json.NewDecoder(rr.Body).Decode(&task)
		if assert.NoError(t, err) {
			assert.Equal(t, *expectedTask, task)
		}
	})

	t.Run("should return error when service fails", func(t *testing.T) {
		t.Parallel()
		mockTaskService := mocks.NewTaskService(t)
		defer mockTaskService.AssertExpectations(t)
		taskHandler := handlers.NewTaskHandler(mockTaskService)

		serviceError := errors.New("service error")
		mockTaskService.On("GetTask", mock.Anything, taskId).Return(nil, serviceError).Once()

		req := httptest.NewRequest(http.MethodGet, "/api/tasks/task-1", nil)
		req.SetPathValue("id", taskId)
		rr := httptest.NewRecorder()

		taskHandler.GetTask(rr, req)

		assert.Equal(t, http.StatusInternalServerError, rr.Code)
	})

	t.Run("should return error 404 if no task was found in repository", func(t *testing.T) {
		t.Parallel()
		mockUserService := mocks.NewUserService(t)
		defer mockUserService.AssertExpectations(t)
		userHandler := handlers.NewUserHandler(mockUserService)

		mockUserService.On("GetUser", mock.Anything, taskId).Return(nil, pgx.ErrNoRows).Once()

		req := httptest.NewRequest(http.MethodGet, "/api/users/task-1", nil)
		req.SetPathValue("id", taskId)
		rr := httptest.NewRecorder()

		userHandler.GetUser(rr, req)

		assert.Equal(t, http.StatusNotFound, rr.Code)
	})
}

func TestTaskHandler_GetTasks(t *testing.T) {
	t.Parallel()
	t.Run("should get all tasks successfully", func(t *testing.T) {
		t.Parallel()
		mockTaskService := mocks.NewTaskService(t)
		defer mockTaskService.AssertExpectations(t)
		taskHandler := handlers.NewTaskHandler(mockTaskService)

		expectedTasks := []models.Task{{ID: "task-1"}, {ID: "task-2"}}
		mockTaskService.On("GetTasks", mock.Anything).Return(expectedTasks, nil).Once()

		req := httptest.NewRequest(http.MethodGet, "/api/tasks/", nil)
		rr := httptest.NewRecorder()

		taskHandler.GetTasks(rr, req)

		assert.Equal(t, http.StatusOK, rr.Code)
		var tasks []models.Task
		err := json.NewDecoder(rr.Body).Decode(&tasks)
		if assert.NoError(t, err) {
			assert.Equal(t, expectedTasks, tasks)
		}
	})
}

func TestTaskHandler_GetTasksForList(t *testing.T) {
	t.Parallel()
	const listId = "list-1"

	t.Run("should get tasks for list successfully", func(t *testing.T) {
		t.Parallel()
		mockTaskService := mocks.NewTaskService(t)
		defer mockTaskService.AssertExpectations(t)
		taskHandler := handlers.NewTaskHandler(mockTaskService)

		expectedTasks := []models.Task{{ID: "task-1", ListID: listId}}
		mockTaskService.On("GetTasksForList", mock.Anything, listId).Return(expectedTasks, nil).Once()

		req := httptest.NewRequest(http.MethodGet, "/api/tasklists/list-1/tasks", nil)
		req.SetPathValue("listId", listId)
		rr := httptest.NewRecorder()

		taskHandler.GetTasksForList(rr, req)

		assert.Equal(t, http.StatusOK, rr.Code)
		var tasks []models.Task
		err := json.NewDecoder(rr.Body).Decode(&tasks)
		if assert.NoError(t, err) {
			assert.Equal(t, expectedTasks, tasks)
		}
	})
}

func TestTaskHandler_UpdateTask(t *testing.T) {
	t.Parallel()
	const taskId = "task-1"

	t.Run("should update task successfully", func(t *testing.T) {
		t.Parallel()
		mockTaskService := mocks.NewTaskService(t)
		defer mockTaskService.AssertExpectations(t)
		taskHandler := handlers.NewTaskHandler(mockTaskService)

		taskToUpdate := &models.Task{ID: taskId, Title: "Updated"}
		mockTaskService.On("UpdateTask", mock.Anything, taskToUpdate).Return(nil).Once()

		reqBody, _ := json.Marshal(taskToUpdate)
		req := httptest.NewRequest(http.MethodPut, "/api/tasks/task-1", bytes.NewBuffer(reqBody))
		req.SetPathValue("id", taskId)
		rr := httptest.NewRecorder()

		taskHandler.UpdateTask(rr, req)

		assert.Equal(t, http.StatusOK, rr.Code)
	})
}

func TestTaskHandler_DeleteTask(t *testing.T) {
	t.Parallel()
	const taskId = "task-1"

	t.Run("should delete task successfully", func(t *testing.T) {
		t.Parallel()
		mockTaskService := mocks.NewTaskService(t)
		defer mockTaskService.AssertExpectations(t)
		taskHandler := handlers.NewTaskHandler(mockTaskService)

		mockTaskService.On("DeleteTask", mock.Anything, taskId).Return(taskId, nil).Once()

		req := httptest.NewRequest(http.MethodDelete, "/api/tasks/task-1", nil)
		req.SetPathValue("id", taskId)
		rr := httptest.NewRecorder()

		taskHandler.DeleteTask(rr, req)

		assert.Equal(t, http.StatusOK, rr.Code)
	})
}
