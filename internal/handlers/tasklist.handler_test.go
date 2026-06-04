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

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestTaskListHandler_CreateList(t *testing.T) {
	t.Parallel()
	const (
		title   = "New List"
		desc    = "A description"
		ownerId = "user-1"
	)

	t.Run("should create list successfully", func(t *testing.T) {
		t.Parallel()
		mockListService := mocks.NewTaskListService(t)
		defer mockListService.AssertExpectations(t)
		mockTaskService := mocks.NewTaskService(t)
		listHandler := handlers.NewTaskListHandler(mockListService, mockTaskService)

		expectedList := &models.TaskList{ID: "list-1", Title: title, Description: desc, Owner: models.User{ID: ownerId}}
		mockListService.On("CreateList", mock.Anything, title, desc, ownerId).Return(expectedList, nil).Once()

		reqBody, _ := json.Marshal(handlers.CreateListRequest{Title: title, Description: desc, OwnerID: ownerId})
		req := httptest.NewRequest(http.MethodPost, "/api/tasklists/", bytes.NewBuffer(reqBody))
		rr := httptest.NewRecorder()

		listHandler.CreateList(rr, req)

		assert.Equal(t, http.StatusCreated, rr.Code)
		var createdList models.TaskList
		err := json.NewDecoder(rr.Body).Decode(&createdList)
		if assert.NoError(t, err) {
			assert.Equal(t, *expectedList, createdList)
		}
	})
}

func TestTaskListHandler_GetList(t *testing.T) {
	t.Parallel()
	const listId = "list-1"

	t.Run("should get list successfully", func(t *testing.T) {
		t.Parallel()
		mockListService := mocks.NewTaskListService(t)
		defer mockListService.AssertExpectations(t)
		mockTaskService := mocks.NewTaskService(t)
		listHandler := handlers.NewTaskListHandler(mockListService, mockTaskService)

		expectedList := &models.TaskList{ID: listId}
		mockListService.On("GetList", mock.Anything, listId).Return(expectedList, nil).Once()

		req := httptest.NewRequest(http.MethodGet, "/api/tasklists/list-1", nil)
		req.SetPathValue("id", listId)
		rr := httptest.NewRecorder()

		listHandler.GetList(rr, req)

		assert.Equal(t, http.StatusOK, rr.Code)
		var list models.TaskList
		err := json.NewDecoder(rr.Body).Decode(&list)
		if assert.NoError(t, err) {
			assert.Equal(t, *expectedList, list)
		}
	})
}

func TestTaskListHandler_GetAllLists(t *testing.T) {
	t.Parallel()
	t.Run("should get all lists successfully", func(t *testing.T) {
		t.Parallel()
		mockListService := mocks.NewTaskListService(t)
		defer mockListService.AssertExpectations(t)
		mockTaskService := mocks.NewTaskService(t)
		listHandler := handlers.NewTaskListHandler(mockListService, mockTaskService)

		expectedLists := []models.TaskList{{ID: "list-1"}, {ID: "list-2"}}
		mockListService.On("GetLists", mock.Anything).Return(expectedLists, nil).Once()

		req := httptest.NewRequest(http.MethodGet, "/api/tasklists/", nil)
		rr := httptest.NewRecorder()

		listHandler.GetAllLists(rr, req)

		assert.Equal(t, http.StatusOK, rr.Code)
		var lists []models.TaskList
		err := json.NewDecoder(rr.Body).Decode(&lists)
		if assert.NoError(t, err) {
			assert.Equal(t, expectedLists, lists)
		}
	})
}

func TestTaskListHandler_DeleteTaskList(t *testing.T) {
	t.Parallel()
	const listId = "list-1"

	t.Run("should delete task list successfully", func(t *testing.T) {
		t.Parallel()
		mockListService := mocks.NewTaskListService(t)
		defer mockListService.AssertExpectations(t)
		mockTaskService := mocks.NewTaskService(t)
		listHandler := handlers.NewTaskListHandler(mockListService, mockTaskService)

		mockListService.On("DeleteList", mock.Anything, listId).Return(listId, nil).Once()

		req := httptest.NewRequest(http.MethodDelete, "/api/tasklists/list-1", nil)
		req.SetPathValue("id", listId)
		rr := httptest.NewRecorder()

		listHandler.DeleteTaskList(rr, req)

		assert.Equal(t, http.StatusOK, rr.Code)
	})
}

func TestTaskListHandler_AddMemberToList(t *testing.T) {
	t.Parallel()
	const (
		listId = "list-1"
		userId = "user-1"
	)

	t.Run("should add member to list successfully", func(t *testing.T) {
		t.Parallel()
		mockListService := mocks.NewTaskListService(t)
		defer mockListService.AssertExpectations(t)
		mockTaskService := mocks.NewTaskService(t)
		listHandler := handlers.NewTaskListHandler(mockListService, mockTaskService)

		mockListService.On("AddMember", mock.Anything, listId, userId).Return(nil).Once()

		reqBody, _ := json.Marshal(handlers.AddMemberRequest{UserId: userId})
		req := httptest.NewRequest(http.MethodPost, "/api/tasklists/list-1/members/", bytes.NewBuffer(reqBody))
		req.SetPathValue("listId", listId)
		rr := httptest.NewRecorder()

		listHandler.AddMemberToList(rr, req)

		assert.Equal(t, http.StatusOK, rr.Code)
	})
}

func TestTaskListHandler_GetListMembers(t *testing.T) {
	t.Parallel()
	const listId = "list-1"

	t.Run("should get list members successfully", func(t *testing.T) {
		t.Parallel()
		mockListService := mocks.NewTaskListService(t)
		defer mockListService.AssertExpectations(t)
		mockTaskService := mocks.NewTaskService(t)
		listHandler := handlers.NewTaskListHandler(mockListService, mockTaskService)

		expectedMembers := []models.User{{ID: "user-1"}, {ID: "user-2"}}
		mockListService.On("GetListUsers", mock.Anything, listId).Return(expectedMembers, nil).Once()

		req := httptest.NewRequest(http.MethodGet, "/api/tasklists/list-1/members/", nil)
		req.SetPathValue("listId", listId)
		rr := httptest.NewRecorder()

		listHandler.GetListMembers(rr, req)

		assert.Equal(t, http.StatusOK, rr.Code)
		var members []models.User
		err := json.NewDecoder(rr.Body).Decode(&members)
		if assert.NoError(t, err) {
			assert.Equal(t, expectedMembers, members)
		}
	})
}

func TestTaskListHandler_RemoveMemberFromList(t *testing.T) {
	t.Parallel()
	const (
		listId = "list-1"
		userId = "user-1"
	)

	t.Run("should remove member from list successfully", func(t *testing.T) {
		t.Parallel()
		mockListService := mocks.NewTaskListService(t)
		defer mockListService.AssertExpectations(t)
		mockTaskService := mocks.NewTaskService(t)
		listHandler := handlers.NewTaskListHandler(mockListService, mockTaskService)

		mockListService.On("RemoveMember", mock.Anything, listId, userId).Return(nil).Once()

		req := httptest.NewRequest(http.MethodDelete, "/api/tasklists/list-1/members/user-1", nil)
		req.SetPathValue("listId", listId)
		req.SetPathValue("userId", userId)
		rr := httptest.NewRecorder()

		listHandler.RemoveMemberFromList(rr, req)

		assert.Equal(t, http.StatusOK, rr.Code)
	})
}

func TestTaskListHandler_GetTasksForList(t *testing.T) {
	t.Parallel()
	const listId = "list-1"

	t.Run("should get tasks for list successfully", func(t *testing.T) {
		t.Parallel()
		mockListService := mocks.NewTaskListService(t)
		mockTaskService := mocks.NewTaskService(t)
		defer mockTaskService.AssertExpectations(t)
		listHandler := handlers.NewTaskListHandler(mockListService, mockTaskService)

		expectedTasks := []models.Task{{ID: "task-1", ListID: listId}}
		mockTaskService.On("GetTasksForList", mock.Anything, listId).Return(expectedTasks, nil).Once()

		req := httptest.NewRequest(http.MethodGet, "/api/tasklists/list-1/tasks", nil)
		req.SetPathValue("listId", listId)
		rr := httptest.NewRecorder()

		listHandler.GetTasksForList(rr, req)

		assert.Equal(t, http.StatusOK, rr.Code)
		var tasks []models.Task
		err := json.NewDecoder(rr.Body).Decode(&tasks)
		if assert.NoError(t, err) {
			assert.Equal(t, expectedTasks, tasks)
		}
	})
}