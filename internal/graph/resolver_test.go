package graph_test

import (
	"context"
	"testing"
	"todo-sap-onboarding/internal/graph"
	"todo-sap-onboarding/internal/graph/model"
	"todo-sap-onboarding/internal/mocks"
	"todo-sap-onboarding/internal/models"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func newTestResolver(t *testing.T) (*graph.Resolver, *mocks.TaskService, *mocks.TaskListService, *mocks.UserService) {
	mockTaskService := mocks.NewTaskService(t)
	mockTaskListService := mocks.NewTaskListService(t)
	mockUserService := mocks.NewUserService(t)

	resolver := &graph.Resolver{}
	resolver.SetTaskService(mockTaskService)
	resolver.SetTasklistService(mockTaskListService)
	resolver.SetUserService(mockUserService)

	return resolver, mockTaskService, mockTaskListService, mockUserService
}

func TestMutationResolver_CreateTasklist(t *testing.T) {
	t.Parallel()
	var (
		title   = "New List"
		desc    = "A description"
		ownerId = "user-1"
	)
	input := model.TasklistInput{OwnerID: ownerId, Title: title, Description: &desc}

	t.Run("should create tasklist successfully", func(t *testing.T) {
		t.Parallel()
		resolver, _, mockTaskListService, _ := newTestResolver(t)
		defer mockTaskListService.AssertExpectations(t)

		expectedList := &models.TaskList{ID: "list-1", Title: title, Description: desc, OwnerID: ownerId}
		mockTaskListService.On("CreateList", mock.Anything, title, desc, ownerId).Return(expectedList, nil).Once()

		list, err := resolver.Mutation().CreateTasklist(t.Context(), input)

		if assert.NoError(t, err) {
			assert.Equal(t, expectedList.ID, list.ID)
			assert.Equal(t, expectedList.Title, list.Title)
		}
	})
}

func TestMutationResolver_DeleteTasklist(t *testing.T) {
	t.Parallel()
	const listId = "list-1"

	t.Run("should delete tasklist successfully", func(t *testing.T) {
		t.Parallel()
		resolver, _, mockTaskListService, _ := newTestResolver(t)
		defer mockTaskListService.AssertExpectations(t)

		mockTaskListService.On("DeleteList", mock.Anything, listId).Return(listId, nil).Once()

		deletedId, err := resolver.Mutation().DeleteTasklist(context.Background(), listId)

		if assert.NoError(t, err) {
			assert.Equal(t, listId, deletedId)
		}
	})
}

func TestMutationResolver_AddMemberToList(t *testing.T) {
	t.Parallel()
	const (
		listId = "list-1"
		userId = "user-1"
	)

	t.Run("should add member to list successfully", func(t *testing.T) {
		t.Parallel()
		resolver, _, mockTaskListService, _ := newTestResolver(t)
		defer mockTaskListService.AssertExpectations(t)

		mockTaskListService.On("AddMember", mock.Anything, listId, userId).Return(nil).Once()

		ok, err := resolver.Mutation().AddMemberToList(context.Background(), listId, userId)

		assert.True(t, ok)
		assert.NoError(t, err)
	})
}

func TestMutationResolver_RemoveMemberFromList(t *testing.T) {
	t.Parallel()
	const (
		listId = "list-1"
		userId = "user-1"
	)

	t.Run("should remove member from list successfully", func(t *testing.T) {
		t.Parallel()
		resolver, _, mockTaskListService, _ := newTestResolver(t)
		defer mockTaskListService.AssertExpectations(t)

		mockTaskListService.On("RemoveMember", mock.Anything, listId, userId).Return(nil).Once()

		ok, err := resolver.Mutation().RemoveMemberFromList(context.Background(), listId, userId)

		assert.True(t, ok)
		assert.NoError(t, err)
	})
}

func TestMutationResolver_CreateUser(t *testing.T) {
	t.Parallel()
	const (
		name  = "Test User"
		email = "test@example.com"
	)
	input := model.UserInput{Email: email, Name: name}

	t.Run("should create user successfully", func(t *testing.T) {
		t.Parallel()
		resolver, _, _, mockUserService := newTestResolver(t)
		defer mockUserService.AssertExpectations(t)

		expectedUser := &models.User{ID: "user-1", Name: name, Email: email}
		mockUserService.On("CreateUser", mock.Anything, name, email).Return(expectedUser, nil).Once()

		user, err := resolver.Mutation().CreateUser(t.Context(), input)

		if assert.NoError(t, err) {
			assert.Equal(t, expectedUser.ID, user.ID)
		}
	})
}

func TestMutationResolver_DeleteUser(t *testing.T) {
	t.Parallel()
	const userId = "user-1"

	t.Run("should delete user successfully", func(t *testing.T) {
		t.Parallel()
		resolver, _, _, mockUserService := newTestResolver(t)
		defer mockUserService.AssertExpectations(t)

		mockUserService.On("DeleteUser", mock.Anything, userId).Return(userId, nil).Once()

		deletedId, err := resolver.Mutation().DeleteUser(context.Background(), userId)

		if assert.NoError(t, err) {
			assert.Equal(t, userId, deletedId)
		}
	})
}

func TestMutationResolver_UpdateUser(t *testing.T) {
	t.Parallel()
	const (
		userId = "user-1"
		name   = "Updated User"
		email  = "updated@example.com"
	)
	input := model.UserInput{Email: email, Name: name}

	t.Run("should update user successfully", func(t *testing.T) {
		t.Parallel()
		resolver, _, _, mockUserService := newTestResolver(t)
		defer mockUserService.AssertExpectations(t)

		userToUpdate := models.User{ID: userId, Name: name, Email: email}
		mockUserService.On("UpdateUser", mock.Anything, userToUpdate).Return(nil).Once()

		ok, err := resolver.Mutation().UpdateUser(context.Background(), userId, input)

		assert.True(t, ok)
		assert.NoError(t, err)
	})
}

func TestMutationResolver_CreateTask(t *testing.T) {
	t.Parallel()
	var (
		listId    = "list-1"
		creatorId = "user-1"
		title     = "New Task"
		desc      = "A description"
	)
	input := model.CreateTaskInput{ListID: listId, CreatorID: creatorId, Title: title, Description: &desc}

	t.Run("should create task successfully", func(t *testing.T) {
		t.Parallel()
		resolver, mockTaskService, _, _ := newTestResolver(t)
		defer mockTaskService.AssertExpectations(t)

		expectedTask := &models.Task{ID: "task-1", Title: title, ListID: listId, CreatorID: creatorId, Description: desc}
		mockTaskService.On("CreateTask", mock.Anything, title, listId, creatorId, desc).Return(expectedTask, nil).Once()

		task, err := resolver.Mutation().CreateTask(context.Background(), input)

		if assert.NoError(t, err) {
			assert.Equal(t, expectedTask.ID, task.ID)
		}
	})
}

func TestMutationResolver_UpdateTask(t *testing.T) {
	t.Parallel()
	var (
		taskId    = "task-1"
		listId    = "list-1"
		creatorId = "user-1"
		title     = "Updated Task"
		desc      = "Updated description"
	)
	input := model.UpdateTaskInput{ListID: listId, CreatorID: creatorId, Title: title, Description: &desc, IsCompleted: true}

	t.Run("should update task successfully", func(t *testing.T) {
		t.Parallel()
		resolver, mockTaskService, _, _ := newTestResolver(t)
		defer mockTaskService.AssertExpectations(t)

		taskToUpdate := &models.Task{ID: taskId, ListID: listId, CreatorID: creatorId, Title: title, Description: desc, IsCompleted: true}
		mockTaskService.On("UpdateTask", mock.Anything, taskToUpdate).Return(nil).Once()

		ok, err := resolver.Mutation().UpdateTask(context.Background(), taskId, input)

		assert.True(t, ok)
		assert.NoError(t, err)
	})
}

func TestMutationResolver_DeleteTask(t *testing.T) {
	t.Parallel()
	const taskId = "task-1"

	t.Run("should delete task successfully", func(t *testing.T) {
		t.Parallel()
		resolver, mockTaskService, _, _ := newTestResolver(t)
		defer mockTaskService.AssertExpectations(t)

		mockTaskService.On("DeleteTask", mock.Anything, taskId).Return(taskId, nil).Once()

		deletedId, err := resolver.Mutation().DeleteTask(context.Background(), taskId)

		if assert.NoError(t, err) {
			assert.Equal(t, taskId, deletedId)
		}
	})
}

func TestQueryResolver_Task(t *testing.T) {
	t.Parallel()
	const taskId = "task-1"

	t.Run("should get task successfully", func(t *testing.T) {
		t.Parallel()
		resolver, mockTaskService, _, _ := newTestResolver(t)
		defer mockTaskService.AssertExpectations(t)

		expectedTask := &models.Task{ID: taskId}
		mockTaskService.On("GetTask", mock.Anything, taskId).Return(expectedTask, nil).Once()

		task, err := resolver.Query().Task(context.Background(), taskId)

		if assert.NoError(t, err) {
			assert.Equal(t, expectedTask.ID, task.ID)
		}
	})
}

func TestQueryResolver_Tasks(t *testing.T) {
	t.Parallel()
	t.Run("should get all tasks successfully", func(t *testing.T) {
		t.Parallel()
		resolver, mockTaskService, _, _ := newTestResolver(t)
		defer mockTaskService.AssertExpectations(t)

		expectedTasks := []models.Task{{ID: "task-1"}, {ID: "task-2"}}
		mockTaskService.On("GetTasks", mock.Anything).Return(expectedTasks, nil).Once()

		tasks, err := resolver.Query().Tasks(context.Background())

		if assert.NoError(t, err) {
			assert.Len(t, tasks, 2)
		}
	})
}

func TestQueryResolver_TasksForList(t *testing.T) {
	t.Parallel()
	const listId = "list-1"

	t.Run("should get tasks for list successfully", func(t *testing.T) {
		t.Parallel()
		resolver, mockTaskService, _, _ := newTestResolver(t)
		defer mockTaskService.AssertExpectations(t)

		expectedTasks := []models.Task{{ID: "task-1", ListID: listId}}
		mockTaskService.On("GetTasksForList", mock.Anything, listId).Return(expectedTasks, nil).Once()

		tasks, err := resolver.Query().TasksForList(context.Background(), listId)

		if assert.NoError(t, err) {
			assert.Len(t, tasks, 1)
		}
	})
}

func TestQueryResolver_User(t *testing.T) {
	t.Parallel()
	const userId = "user-1"

	t.Run("should get user successfully", func(t *testing.T) {
		t.Parallel()
		resolver, _, _, mockUserService := newTestResolver(t)
		defer mockUserService.AssertExpectations(t)

		expectedUser := &models.User{ID: userId}
		mockUserService.On("GetUser", mock.Anything, userId).Return(expectedUser, nil).Once()

		user, err := resolver.Query().User(context.Background(), userId)

		if assert.NoError(t, err) {
			assert.Equal(t, expectedUser.ID, user.ID)
		}
	})
}

func TestQueryResolver_Users(t *testing.T) {
	t.Parallel()
	t.Run("should get all users successfully", func(t *testing.T) {
		t.Parallel()
		resolver, _, _, mockUserService := newTestResolver(t)
		defer mockUserService.AssertExpectations(t)

		expectedUsers := []models.User{{ID: "user-1"}, {ID: "user-2"}}
		mockUserService.On("GetUsers", mock.Anything).Return(expectedUsers, nil).Once()

		users, err := resolver.Query().Users(context.Background())

		if assert.NoError(t, err) {
			assert.Len(t, users, 2)
		}
	})
}

func TestQueryResolver_Tasklist(t *testing.T) {
	t.Parallel()
	const listId = "list-1"

	t.Run("should get tasklist successfully", func(t *testing.T) {
		t.Parallel()
		resolver, _, mockTaskListService, _ := newTestResolver(t)
		defer mockTaskListService.AssertExpectations(t)

		expectedList := &models.TaskList{ID: listId}
		mockTaskListService.On("GetList", mock.Anything, listId).Return(expectedList, nil).Once()

		list, err := resolver.Query().Tasklist(context.Background(), listId)

		if assert.NoError(t, err) {
			assert.Equal(t, expectedList.ID, list.ID)
		}
	})
}

func TestQueryResolver_Tasklists(t *testing.T) {
	t.Parallel()
	t.Run("should get all tasklists successfully", func(t *testing.T) {
		t.Parallel()
		resolver, _, mockTaskListService, _ := newTestResolver(t)
		defer mockTaskListService.AssertExpectations(t)

		expectedLists := []models.TaskList{{ID: "list-1"}, {ID: "list-2"}}
		mockTaskListService.On("GetLists", mock.Anything).Return(expectedLists, nil).Once()

		lists, err := resolver.Query().Tasklists(context.Background())

		if assert.NoError(t, err) {
			assert.Len(t, lists, 2)
		}
	})
}

func TestQueryResolver_ListMembers(t *testing.T) {
	t.Parallel()
	const listId = "list-1"

	t.Run("should get list members successfully", func(t *testing.T) {
		t.Parallel()
		resolver, _, mockTaskListService, _ := newTestResolver(t)
		defer mockTaskListService.AssertExpectations(t)

		expectedMembers := []models.User{{ID: "user-1"}, {ID: "user-2"}}
		mockTaskListService.On("GetListMembers", mock.Anything, listId).Return(expectedMembers, nil).Once()

		members, err := resolver.Query().ListMembers(context.Background(), listId)

		if assert.NoError(t, err) {
			assert.Len(t, members, 2)
		}
	})
}
