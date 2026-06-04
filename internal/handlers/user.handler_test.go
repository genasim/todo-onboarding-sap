package handlers_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"todo-sap-onboarding/internal/handlers"
	"todo-sap-onboarding/internal/middleware"
	"todo-sap-onboarding/internal/mocks"
	"todo-sap-onboarding/internal/models"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestUserHandler_CreateUser(t *testing.T) {
	t.Parallel()
	const (
		userName  = "testuser"
		userEmail = "test@example.com"
	)

	t.Run("should create user successfully", func(t *testing.T) {
		t.Parallel()
		mockUserService := mocks.NewUserService(t)
		defer mockUserService.AssertExpectations(t)
		userHandler := handlers.NewUserHandler(mockUserService)

		expectedUser := &models.User{ID: "user-1", Name: userName, Email: userEmail}
		mockUserService.On("CreateUser", mock.Anything, userName, userEmail).Return(expectedUser, nil).Once()

		req := httptest.NewRequest(http.MethodPost, "/api/users/", nil)
		ctx := context.WithValue(req.Context(), middleware.GitHubUserKey, &middleware.GitHubUser{Username: userName, Email: userEmail})
		req = req.WithContext(ctx)
		rr := httptest.NewRecorder()

		userHandler.CreateUser(rr, req)

		assert.Equal(t, http.StatusCreated, rr.Code)
		var createdUser models.User
		err := json.NewDecoder(rr.Body).Decode(&createdUser)
		if assert.NoError(t, err) {
			assert.Equal(t, *expectedUser, createdUser)
		}
	})

	t.Run("should return error on missing github user", func(t *testing.T) {
		t.Parallel()
		mockUserService := mocks.NewUserService(t)
		defer mockUserService.AssertExpectations(t)
		userHandler := handlers.NewUserHandler(mockUserService)

		req := httptest.NewRequest(http.MethodPost, "/api/users/", nil)
		rr := httptest.NewRecorder()

		userHandler.CreateUser(rr, req)

		assert.Equal(t, http.StatusBadRequest, rr.Code)
		mockUserService.AssertNotCalled(t, "CreateUser")
	})
}

func TestUserHandler_GetUser(t *testing.T) {
	t.Parallel()
	const userId = "user-1"

	t.Run("should get user successfully", func(t *testing.T) {
		t.Parallel()
		mockUserService := mocks.NewUserService(t)
		defer mockUserService.AssertExpectations(t)
		userHandler := handlers.NewUserHandler(mockUserService)

		expectedUser := &models.User{ID: userId}
		mockUserService.On("GetUser", mock.Anything, userId).Return(expectedUser, nil).Once()

		req := httptest.NewRequest(http.MethodGet, "/api/users/user-1", nil)
		req.SetPathValue("id", userId)
		rr := httptest.NewRecorder()

		userHandler.GetUser(rr, req)

		assert.Equal(t, http.StatusOK, rr.Code)
		var user models.User
		err := json.NewDecoder(rr.Body).Decode(&user)
		if assert.NoError(t, err) {
			assert.Equal(t, *expectedUser, user)
		}
	})

	t.Run("should return error 404 if no user was found in repository", func(t *testing.T) {
		t.Parallel()
		mockUserService := mocks.NewUserService(t)
		defer mockUserService.AssertExpectations(t)
		userHandler := handlers.NewUserHandler(mockUserService)

		mockUserService.On("GetUser", mock.Anything, userId).Return(nil, pgx.ErrNoRows).Once()

		req := httptest.NewRequest(http.MethodGet, "/api/users/user-1", nil)
		req.SetPathValue("id", userId)
		rr := httptest.NewRecorder()

		userHandler.GetUser(rr, req)

		assert.Equal(t, http.StatusNotFound, rr.Code)
	})
}

func TestUserHandler_GetAllUsers(t *testing.T) {
	t.Parallel()
	t.Run("should get all users successfully", func(t *testing.T) {
		t.Parallel()
		mockUserService := mocks.NewUserService(t)
		defer mockUserService.AssertExpectations(t)
		userHandler := handlers.NewUserHandler(mockUserService)

		expectedUsers := []models.User{{ID: "user-1"}, {ID: "user-2"}}
		mockUserService.On("GetUsers", mock.Anything).Return(expectedUsers, nil).Once()

		req := httptest.NewRequest(http.MethodGet, "/api/users/", nil)
		rr := httptest.NewRecorder()

		userHandler.GetAllUsers(rr, req)

		assert.Equal(t, http.StatusOK, rr.Code)
		var users []models.User
		err := json.NewDecoder(rr.Body).Decode(&users)
		if assert.NoError(t, err) {
			assert.Equal(t, expectedUsers, users)
		}
	})
}

func TestUserHandler_UpdateUser(t *testing.T) {
	t.Parallel()
	const userId = "user-1"

	t.Run("should update user successfully", func(t *testing.T) {
		t.Parallel()
		mockUserService := mocks.NewUserService(t)
		defer mockUserService.AssertExpectations(t)
		userHandler := handlers.NewUserHandler(mockUserService)

		userToUpdate := models.User{ID: userId, Name: "updated", Email: "u@a.com"}
		mockUserService.On("UpdateUser", mock.Anything, userToUpdate).Return(nil).Once()

		reqBody, _ := json.Marshal(models.UserDto{Name: "updated", Email: "u@a.com"})
		req := httptest.NewRequest(http.MethodPut, "/api/users/user-1", bytes.NewBuffer(reqBody))
		req.SetPathValue("id", userId)
		rr := httptest.NewRecorder()

		userHandler.UpdateUser(rr, req)

		assert.Equal(t, http.StatusNoContent, rr.Code)
	})
}

func TestUserHandler_DeleteUser(t *testing.T) {
	t.Parallel()
	const userId = "user-1"

	t.Run("should delete user successfully", func(t *testing.T) {
		t.Parallel()
		mockUserService := mocks.NewUserService(t)
		defer mockUserService.AssertExpectations(t)
		userHandler := handlers.NewUserHandler(mockUserService)

		mockUserService.On("DeleteUser", mock.Anything, userId).Return(userId, nil).Once()

		req := httptest.NewRequest(http.MethodDelete, "/api/users/user-1", nil)
		req.SetPathValue("id", userId)
		rr := httptest.NewRecorder()

		userHandler.DeleteUser(rr, req)

		assert.Equal(t, http.StatusOK, rr.Code)
	})
}
