package handlers_test

import (
	"bytes"
	"encoding/json"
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
		mockListService := mocks.NewMockTaskListService(t)
		mockTaskService := mocks.NewMockTaskService(t)
		mockTasklistMembersService := mocks.NewMockTasklistMembersService(t)
		mockUsersService := mocks.NewMockUserService(t)
		listHandler := handlers.NewTaskListHandler(mockListService, mockTaskService, mockTasklistMembersService, mockUsersService)

		expectedList := &models.TaskList{ID: "list-1", Title: title, Description: desc, OwnerID: ownerId}
		mockListService.EXPECT().CreateList(mock.Anything, title, desc, ownerId).Return(expectedList, nil).Once()

		reqBody, _ := json.Marshal(handlers.CreateListRequest{Title: title, Description: desc})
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
		mockListService := mocks.NewMockTaskListService(t)
		mockTaskService := mocks.NewMockTaskService(t)
		mockTasklistMembersService := mocks.NewMockTasklistMembersService(t)
		mockUsersService := mocks.NewMockUserService(t)
		listHandler := handlers.NewTaskListHandler(mockListService, mockTaskService, mockTasklistMembersService, mockUsersService)

		expectedList := &models.TaskList{ID: listId}
		expectedTasks := []*models.Task{{ID: "task-1", ListID: listId}}
		expectedMembers := []*models.User{{ID: "user-1"}}
		mockListService.EXPECT().GetList(mock.Anything, listId).Return(expectedList, nil).Once()
		mockTaskService.EXPECT().GetTasksForList(mock.Anything, listId).Return(expectedTasks, nil).Once()
		mockTasklistMembersService.EXPECT().GetListMembers(mock.Anything, listId).Return(expectedMembers, nil).Once()

		req := httptest.NewRequest(http.MethodGet, "/api/tasklists/list-1", nil)
		req.SetPathValue("id", listId)
		rr := httptest.NewRecorder()

		listHandler.GetTasklist(rr, req)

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
		mockListService := mocks.NewMockTaskListService(t)
		mockTaskService := mocks.NewMockTaskService(t)
		mockTasklistMembersService := mocks.NewMockTasklistMembersService(t)
		mockUsersService := mocks.NewMockUserService(t)
		listHandler := handlers.NewTaskListHandler(mockListService, mockTaskService, mockTasklistMembersService, mockUsersService)

		expectedLists := []*models.TaskList{{ID: "list-1"}, {ID: "list-2"}}
		mockListService.EXPECT().GetLists(mock.Anything).Return(expectedLists, nil).Once()

		req := httptest.NewRequest(http.MethodGet, "/api/tasklists/", nil)
		rr := httptest.NewRecorder()

		listHandler.GetAllLists(rr, req)

		assert.Equal(t, http.StatusOK, rr.Code)
		var lists []*models.TaskList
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
		mockListService := mocks.NewMockTaskListService(t)
		mockTaskService := mocks.NewMockTaskService(t)
		mockTasklistMembersService := mocks.NewMockTasklistMembersService(t)
		mockUsersService := mocks.NewMockUserService(t)
		listHandler := handlers.NewTaskListHandler(mockListService, mockTaskService, mockTasklistMembersService, mockUsersService)

		mockListService.EXPECT().DeleteList(mock.Anything, listId).Return(listId, nil).Once()

		req := httptest.NewRequest(http.MethodDelete, "/api/tasklists/list-1", nil)
		req.SetPathValue("id", listId)
		rr := httptest.NewRecorder()

		listHandler.DeleteTaskList(rr, req)

		assert.Equal(t, http.StatusOK, rr.Code)
	})
}

func TestTaskListHandler_GetTasksForList(t *testing.T) {
	t.Parallel()
	const listId = "list-1"

	t.Run("should get tasks for list successfully", func(t *testing.T) {
		t.Parallel()
		mockListService := mocks.NewMockTaskListService(t)
		mockTaskService := mocks.NewMockTaskService(t)
		mockTasklistMembersService := mocks.NewMockTasklistMembersService(t)
		mockUsersService := mocks.NewMockUserService(t)
		listHandler := handlers.NewTaskListHandler(mockListService, mockTaskService, mockTasklistMembersService, mockUsersService)

		expectedTasks := []*models.Task{{ID: "task-1", ListID: listId}}
		mockTaskService.EXPECT().GetTasksForList(mock.Anything, listId).Return(expectedTasks, nil).Once()

		req := httptest.NewRequest(http.MethodGet, "/api/tasklists/list-1/tasks", nil)
		req.SetPathValue("listId", listId)
		rr := httptest.NewRecorder()

		listHandler.GetTasksForList(rr, req)

		assert.Equal(t, http.StatusOK, rr.Code)
		var tasks []*models.Task
		err := json.NewDecoder(rr.Body).Decode(&tasks)
		if assert.NoError(t, err) {
			assert.Equal(t, expectedTasks, tasks)
		}
	})
}
