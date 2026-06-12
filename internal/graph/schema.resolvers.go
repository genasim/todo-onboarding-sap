package graph

import (
	"context"
	"errors"
	"fmt"
	"todo-sap-onboarding/internal/auth"
	"todo-sap-onboarding/internal/graph/dataloader"
	graphModel "todo-sap-onboarding/internal/graph/model"
	"todo-sap-onboarding/internal/middleware"
	"todo-sap-onboarding/internal/models"

	"github.com/samber/lo"
)

// CreateTasklist is the resolver for the createTasklist field.
func (r *mutationResolver) CreateTasklist(ctx context.Context, input graphModel.TasklistInput) (*graphModel.Tasklist, error) {
	var description string
	if input.Description != nil {
		description = *input.Description
	}
	res, err := r.tasklistService.CreateList(ctx, input.Title, description, input.OwnerID)
	if err != nil {
		return nil, fmt.Errorf("failed to create tasklist: %w", err)
	}

	graphqlTasklist := models.TaskListToGraphql(res)
	return &graphqlTasklist, nil
}

// DeleteTasklist is the resolver for the deleteTasklist field.
func (r *mutationResolver) DeleteTasklist(ctx context.Context, id string) (string, error) {
	deletedId, err := r.tasklistService.DeleteList(ctx, id)
	if err != nil {
		return "", fmt.Errorf("failed to delete tasklist: %w", err)
	}
	return deletedId, nil
}

// AddMemberToList is the resolver for the addMemberToList field.
func (r *mutationResolver) AddMemberToList(ctx context.Context, listID string, userID string) (bool, error) {
	err := r.tasklistMembersService.AddUserToList(ctx, listID, userID)
	if err != nil {
		return false, fmt.Errorf("failed to add member with id %s to tasklist with id %s: %w", userID, listID, err)
	}
	return true, nil
}

// RemoveMemberFromList is the resolver for the removeMemberFromList field.
func (r *mutationResolver) RemoveMemberFromList(ctx context.Context, listID string, userID string) (bool, error) {
	err := r.tasklistMembersService.RemoveUserFromList(ctx, listID, userID)
	if err != nil {
		return false, fmt.Errorf("failed to remove member with id %s from list with id %s: %w", userID, listID, err)
	}
	return true, nil
}

// CreateUser is the resolver for the createUser field.
func (r *mutationResolver) CreateUser(ctx context.Context) (*graphModel.User, error) {
	githubUser, ok := ctx.Value(middleware.GitHubUserKey).(*auth.GitHubUser)
	if !ok || githubUser == nil {
		return nil, errors.New("could not retrieve Github user info from request")
	}
	user, err := r.userService.CreateUser(ctx, githubUser.Username, githubUser.Email)
	if err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}
	graphqlUser := models.UserToGraphql(*user)
	return &graphqlUser, nil
}

// DeleteUser is the resolver for the deleteUser field.
func (r *mutationResolver) DeleteUser(ctx context.Context, id string) (string, error) {
	deletedUserId, err := r.userService.DeleteUser(ctx, id)
	if err != nil {
		return "", fmt.Errorf("failed to delete user with id %s: %w", id, err)
	}
	return deletedUserId, nil
}

// UpdateUser is the resolver for the updateUser field.
func (r *mutationResolver) UpdateUser(ctx context.Context, id string, input graphModel.UserInput) (bool, error) {
	user := models.User{ID: id, Name: input.Name, Email: input.Email}
	err := r.userService.UpdateUser(ctx, user)
	if err != nil {
		return false, fmt.Errorf("failed to update user: %w", err)
	}
	return true, nil
}

// CreateTask is the resolver for the createTask field.
func (r *mutationResolver) CreateTask(ctx context.Context, input graphModel.CreateTaskInput) (*graphModel.Task, error) {
	var description string
	if input.Description != nil {
		description = *input.Description
	}
	task, err := r.taskService.CreateTask(ctx, input.Title, input.ListID, input.CreatorID, description)
	if err != nil {
		return nil, fmt.Errorf("failed to create task: %w", err)
	}
	graphqlTask := models.TaskToGraphql(task)
	return &graphqlTask, nil
}

// UpdateTask is the resolver for the updateTask field.
func (r *mutationResolver) UpdateTask(ctx context.Context, id string, input graphModel.UpdateTaskInput) (bool, error) {
	var description string
	if input.Description != nil {
		description = *input.Description
	}
	task := &models.Task{
		ID:          id,
		ListID:      input.ListID,
		CreatorID:   input.CreatorID,
		Title:       input.Title,
		Description: description,
		IsCompleted: input.IsCompleted,
	}
	err := r.taskService.UpdateTask(ctx, task)
	if err != nil {
		return false, fmt.Errorf("failed to update task: %w", err)
	}
	return true, nil
}

// DeleteTask is the resolver for the deleteTask field.
func (r *mutationResolver) DeleteTask(ctx context.Context, id string) (string, error) {
	deletedId, err := r.taskService.DeleteTask(ctx, id)
	if err != nil {
		return "", fmt.Errorf("failed to delete task: %w", err)
	}
	return deletedId, nil
}

// Task is the resolver for the task field.
func (r *queryResolver) Task(ctx context.Context, id string) (*graphModel.Task, error) {
	return dataloader.For(ctx).TaskLoader.Load(ctx, id)
}

// Tasks is the resolver for the tasks field.
func (r *queryResolver) Tasks(ctx context.Context) ([]*graphModel.Task, error) {
	tasks, err := r.taskService.GetTasks(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get tasks: %w", err)
	}
	return lo.Map(tasks, func(task models.Task, _ int) *graphModel.Task {
		graphqlTask := models.TaskToGraphql(&task)
		return &graphqlTask
	}), nil
}

// User is the resolver for the user field.
func (r *queryResolver) User(ctx context.Context, id string) (*graphModel.User, error) {
	return dataloader.For(ctx).UserLoader.Load(ctx, id)
}

// Users is the resolver for the users field.
func (r *queryResolver) Users(ctx context.Context) ([]*graphModel.User, error) {
	users, err := r.userService.GetUsers(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch users: %w", err)
	}

	return lo.Map(users, func(user models.User, _ int) *graphModel.User {
		graphqlUser := models.UserToGraphql(user)
		return &graphqlUser
	}), nil
}

// Tasklist is the resolver for the tasklist field.
func (r *queryResolver) Tasklist(ctx context.Context, id string) (*graphModel.Tasklist, error) {
	return dataloader.For(ctx).TaskListLoader.Load(ctx, id)
}

// Tasklists is the resolver for the tasklists field.
func (r *queryResolver) Tasklists(ctx context.Context) ([]*graphModel.Tasklist, error) {
	lists, err := r.tasklistService.GetLists(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get tasklists: %w", err)
	}
	return lo.Map(lists, func(list models.TaskList, _ int) *graphModel.Tasklist {
		graphqlTasklist := models.TaskListToGraphql(&list)
		return &graphqlTasklist
	}), nil
}

// Creator is the resolver for the creator field.
func (r *taskResolver) Creator(ctx context.Context, obj *graphModel.Task) (*graphModel.User, error) {
	return dataloader.For(ctx).UserLoader.Load(ctx, obj.CreatorID)
}

// Tasklist is the resolver for the tasklist field.
func (r *taskResolver) Tasklist(ctx context.Context, obj *graphModel.Task) (*graphModel.Tasklist, error) {
	return dataloader.For(ctx).TaskListLoader.Load(ctx, obj.ListID)
}

// Owner is the resolver for the owner field.
func (r *tasklistResolver) Owner(ctx context.Context, obj *graphModel.Tasklist) (*graphModel.User, error) {
	return dataloader.For(ctx).UserLoader.Load(ctx, obj.OwnerID)
}

// Members is the resolver for the members field.
func (r *tasklistResolver) Members(ctx context.Context, obj *graphModel.Tasklist) ([]*graphModel.User, error) {
	return dataloader.For(ctx).MembersLoader.Load(ctx, obj.ID)
}

// Tasks is the sub-resolver for the tasks field of [graphModel.Tasklist].
func (r *tasklistResolver) Tasks(ctx context.Context, obj *graphModel.Tasklist) ([]*graphModel.Task, error) {
	return dataloader.For(ctx).TasksForListLoader.Load(ctx, obj.ID)
}

// Tasks is the resolver for the tasks field.
func (r *userResolver) Tasks(ctx context.Context, obj *graphModel.User) ([]*graphModel.Task, error) {
	return dataloader.For(ctx).TasksForUserLoader.Load(ctx, obj.ID)
}

// Tasklists is the resolver for the tasklists field.
func (r *userResolver) Tasklists(ctx context.Context, obj *graphModel.User) ([]*graphModel.Tasklist, error) {
	lists, err := r.tasklistService.GetListsByOwner(ctx, obj.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to get lists for member: %w", err)
	}
	return lo.Map(lists, func(list models.TaskList, _ int) *graphModel.Tasklist {
		graphqlTasklist := models.TaskListToGraphql(&list)
		return &graphqlTasklist
	}), nil
}

// Mutation returns MutationResolver implementation.
func (r *Resolver) Mutation() MutationResolver { return &mutationResolver{r} }

// Query returns QueryResolver implementation.
func (r *Resolver) Query() QueryResolver { return &queryResolver{r} }

// Task returns TaskResolver implementation.
func (r *Resolver) Task() TaskResolver { return &taskResolver{r} }

// Tasklist returns TasklistResolver implementation.
func (r *Resolver) Tasklist() TasklistResolver { return &tasklistResolver{r} }

// User returns UserResolver implementation.
func (r *Resolver) User() UserResolver { return &userResolver{r} }

type mutationResolver struct{ *Resolver }
type queryResolver struct{ *Resolver }
type taskResolver struct{ *Resolver }
type tasklistResolver struct{ *Resolver }
type userResolver struct{ *Resolver }
