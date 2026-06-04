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

func TestUserService_CreateUser(t *testing.T) {
	t.Parallel()
	t.Run("should create user successfully", func(t *testing.T) {
		t.Parallel()
		mockRepo := mocks.NewRepository[models.UserDto, models.User](t)
		defer mockRepo.AssertExpectations(t)
		userService := services.NewUserService(mockRepo)

		const name, email = "John Doe", "john.doe@example.com"
		userDto := *models.NewUserDto(name, email)
		expectedUser := &models.User{ID: "some-uuid", Name: name, Email: email}

		mockRepo.On("Create", t.Context(), userDto).Return(expectedUser, nil).Once()
		createdUser, err := userService.CreateUser(t.Context(), name, email)

		if assert.NoError(t, err) {
			assert.Equal(t, expectedUser, createdUser)
		}
	})

	testsInvalidInput := []struct {
		name            string
		username, email string
	}{
		{"should return error because of empty name", "", "john.doe@example.com "},
		{"should return error because of empty email", "John Doe", ""},
	}
	for _, tt := range testsInvalidInput {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			mockRepo := mocks.NewRepository[models.UserDto, models.User](t)
			defer mockRepo.AssertExpectations(t)
			userService := services.NewUserService(mockRepo)

			newUser, err := userService.CreateUser(t.Context(), tt.username, tt.email)
			assert.Error(t, err)
			assert.Nil(t, newUser)
		})
	}

	t.Run("should return error when repository fails", func(t *testing.T) {
		t.Parallel()
		mockRepo := mocks.NewRepository[models.UserDto, models.User](t)
		defer mockRepo.AssertExpectations(t)
		userService := services.NewUserService(mockRepo)

		const name, email = "John Doe", "john.doe@example.com"
		userDto := models.NewUserDto(name, email)
		repoError := errors.New("database error")

		mockRepo.On("Create", mock.Anything, *userDto).Return(nil, repoError).Once()

		createdUser, err := userService.CreateUser(t.Context(), name, email)

		assert.Error(t, err)
		assert.Nil(t, createdUser)
		assert.Equal(t, repoError, err)
	})
}

func TestUserService_GetUser(t *testing.T) {
	t.Parallel()
	t.Run("should get user successfully", func(t *testing.T) {
		t.Parallel()
		mockRepo := mocks.NewRepository[models.UserDto, models.User](t)
		defer mockRepo.AssertExpectations(t)
		userService := services.NewUserService(mockRepo)

		const userID = "user-123"
		expectedUser := &models.User{ID: userID, Name: "Test User", Email: "test@example.com"}
		mockRepo.On("FetchByID", t.Context(), userID).Return(expectedUser, nil).Once()

		user, err := userService.GetUser(t.Context(), userID)

		if assert.NoError(t, err) {
			assert.Equal(t, expectedUser, user)
		}
	})

	t.Run("should return error when user not found", func(t *testing.T) {
		t.Parallel()
		mockRepo := mocks.NewRepository[models.UserDto, models.User](t)
		defer mockRepo.AssertExpectations(t)
		userService := services.NewUserService(mockRepo)

		const userID = "non-existent-id"
		repoError := errors.New("not found")

		mockRepo.On("FetchByID", t.Context(), userID).Return(nil, repoError).Once()

		user, err := userService.GetUser(t.Context(), userID)

		assert.ErrorIs(t, err, repoError)
		assert.Nil(t, user)
	})

	t.Run("should return error for empty user ID", func(t *testing.T) {
		t.Parallel()
		mockRepo := mocks.NewRepository[models.UserDto, models.User](t)
		defer mockRepo.AssertExpectations(t)
		userService := services.NewUserService(mockRepo)

		user, err := userService.GetUser(t.Context(), "")

		assert.Error(t, err)
		assert.Nil(t, user)
		mockRepo.AssertNotCalled(t, "FetchByID")
	})
}

func TestUserService_GetUsers(t *testing.T) {
	t.Parallel()
	t.Run("should get all users successfully", func(t *testing.T) {
		t.Parallel()
		mockRepo := mocks.NewRepository[models.UserDto, models.User](t)
		defer mockRepo.AssertExpectations(t)
		userService := services.NewUserService(mockRepo)

		expectedUsers := []models.User{
			{ID: "user-1", Name: "User One", Email: "one@test.com"},
			{ID: "user-2", Name: "User Two", Email: "two@test.com"},
		}
		mockRepo.On("FetchAll", t.Context()).Return(expectedUsers, nil).Once()

		users, err := userService.GetUsers(t.Context())

		if assert.NoError(t, err) {
			assert.Equal(t, expectedUsers, users)
		}
	})

	t.Run("should return error when repository fails", func(t *testing.T) {
		t.Parallel()
		mockRepo := mocks.NewRepository[models.UserDto, models.User](t)
		defer mockRepo.AssertExpectations(t)
		userService := services.NewUserService(mockRepo)

		repoError := errors.New("database error")
		mockRepo.On("FetchAll", t.Context()).Return(nil, repoError).Once()

		users, err := userService.GetUsers(t.Context())

		assert.ErrorIs(t, err, repoError)
		assert.Nil(t, users)
	})
}

func TestUserService_UpdateUser(t *testing.T) {
	t.Parallel()
	t.Run("should update user successfully", func(t *testing.T) {
		t.Parallel()
		mockRepo := mocks.NewRepository[models.UserDto, models.User](t)
		defer mockRepo.AssertExpectations(t)
		userService := services.NewUserService(mockRepo)

		userToUpdate := models.User{ID: "user-123", Name: "Updated Name", Email: "updated@example.com"}
		mockRepo.On("Update", t.Context(), &userToUpdate).Return(nil).Once()

		err := userService.UpdateUser(t.Context(), userToUpdate)

		assert.NoError(t, err)
	})

	t.Run("should return error when repository fails", func(t *testing.T) {
		t.Parallel()
		mockRepo := mocks.NewRepository[models.UserDto, models.User](t)
		defer mockRepo.AssertExpectations(t)
		userService := services.NewUserService(mockRepo)

		userToUpdate := models.User{ID: "user-123", Name: "Updated Name", Email: "updated@example.com"}
		repoError := errors.New("database error")
		mockRepo.On("Update", t.Context(), &userToUpdate).Return(repoError).Once()

		err := userService.UpdateUser(t.Context(), userToUpdate)

		assert.ErrorIs(t, err, repoError)
	})
}

func TestUserService_DeleteUser(t *testing.T) {
	t.Parallel()
	t.Run("should delete user successfully", func(t *testing.T) {
		t.Parallel()
		mockRepo := mocks.NewRepository[models.UserDto, models.User](t)
		defer mockRepo.AssertExpectations(t)
		userService := services.NewUserService(mockRepo)

		const userID = "user-123"
		mockRepo.On("Delete", t.Context(), userID).Return(userID, nil).Once()

		deletedID, err := userService.DeleteUser(t.Context(), userID)

		if assert.NoError(t, err) {
			assert.Equal(t, userID, deletedID)
		}
	})

	t.Run("should return error when repository fails", func(t *testing.T) {
		t.Parallel()
		mockRepo := mocks.NewRepository[models.UserDto, models.User](t)
		defer mockRepo.AssertExpectations(t)
		userService := services.NewUserService(mockRepo)

		const userID = "user-123"
		repoError := errors.New("database error")
		mockRepo.On("Delete", t.Context(), userID).Return("", repoError).Once()

		deletedID, err := userService.DeleteUser(t.Context(), userID)

		assert.ErrorIs(t, err, repoError)
		assert.Empty(t, deletedID)
	})

	t.Run("should return error for empty user ID", func(t *testing.T) {
		t.Parallel()
		mockRepo := mocks.NewRepository[models.UserDto, models.User](t)
		userService := services.NewUserService(mockRepo)

		deletedId, err := userService.DeleteUser(t.Context(), "")
		assert.Error(t, err)
		assert.Empty(t, deletedId)
	})
}
