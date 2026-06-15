package dataloaders

import (
	"context"
	"time"
	graphModels "todo-sap-onboarding/internal/graph/model"
	"todo-sap-onboarding/internal/models"
	"todo-sap-onboarding/internal/services"

	"github.com/samber/lo"
	"github.com/vikstrous/dataloadgen"
)

type Loaders struct {
	UserLoader                  *dataloadgen.Loader[string, *graphModels.User]
	TaskLoader                  *dataloadgen.Loader[string, *graphModels.Task]
	TaskListLoader              *dataloadgen.Loader[string, *graphModels.Tasklist]
	UserTasksLoader             *dataloadgen.Loader[string, []*graphModels.Task]
	TasklistMembersLoader       *dataloadgen.Loader[string, []*graphModels.User]
	TasklistTasksLoader         *dataloadgen.Loader[string, []*graphModels.Task]
	UserMemberInTasklistsLoader *dataloadgen.Loader[string, []*graphModels.Tasklist]
}

type Batcher[T any] = func(ctx context.Context, keys []string) ([]T, []error)
type MappedBatcher[T any] = func(ctx context.Context, keys []string) ([][]T, []error)

func NewLoaders(taskService services.TaskService, tasklistService services.TaskListService, userService services.UserService, tasklistMembersService services.TasklistMembersService) *Loaders {
	userBatcher := newUserBatcher(userService)
	taskBatcher := newTaskBatcher(taskService)
	tasklistBatcher := newTasklistBatcher(tasklistService)
	userTasksBatcher := newUserTasksBatcher(taskService)
	tasklistMembersBatcher := newTasklistMembersBatcher(tasklistMembersService)
	tasklistTasksBatcher := newTasklistTasksBatcher(taskService)
	userMemberInTasklistsBatcher := newUserMemberInTasklistsBatcher(tasklistMembersService)

	return &Loaders{
		UserLoader:                  dataloadgen.NewLoader[string, *graphModels.User](userBatcher, dataloadgen.WithWait(time.Millisecond)),
		TaskLoader:                  dataloadgen.NewLoader[string, *graphModels.Task](taskBatcher, dataloadgen.WithWait(time.Millisecond)),
		TaskListLoader:              dataloadgen.NewLoader[string, *graphModels.Tasklist](tasklistBatcher, dataloadgen.WithWait(time.Millisecond)),
		UserTasksLoader:             dataloadgen.NewLoader[string, []*graphModels.Task](userTasksBatcher, dataloadgen.WithWait(time.Millisecond)),
		TasklistMembersLoader:       dataloadgen.NewLoader[string, []*graphModels.User](tasklistMembersBatcher, dataloadgen.WithWait(time.Millisecond)),
		TasklistTasksLoader:         dataloadgen.NewLoader[string, []*graphModels.Task](tasklistTasksBatcher, dataloadgen.WithWait(time.Millisecond)),
		UserMemberInTasklistsLoader: dataloadgen.NewLoader[string, []*graphModels.Tasklist](userMemberInTasklistsBatcher, dataloadgen.WithWait(time.Millisecond)),
	}
}

func newUserBatcher(service services.UserService) Batcher[*graphModels.User] {
	return func(ctx context.Context, keys []string) ([]*graphModels.User, []error) {
		users, errors := service.GetUsersByIDs(ctx, keys)
		return lo.Map(users, func(item *models.User, _ int) *graphModels.User {
			return new(models.UserToGraphql(item))
		}), errors
	}
}

func newTaskBatcher(service services.TaskService) Batcher[*graphModels.Task] {
	return func(ctx context.Context, keys []string) ([]*graphModels.Task, []error) {
		tasks, errors := service.GetTasksBulkedByIDs(ctx, keys)
		return lo.Map(tasks, func(item *models.Task, _ int) *graphModels.Task {
			return new(models.TaskToGraphql(item))
		}), errors
	}
}

func newTasklistBatcher(service services.TaskListService) Batcher[*graphModels.Tasklist] {
	return func(ctx context.Context, keys []string) ([]*graphModels.Tasklist, []error) {
		list, errors := service.GetListsBulkedByIDs(ctx, keys)
		return lo.Map(list, func(item *models.TaskList, _ int) *graphModels.Tasklist {
			return new(models.TaskListToGraphql(item))
		}), errors
	}
}

func newUserTasksBatcher(service services.TaskService) MappedBatcher[*graphModels.Task] {
	return func(ctx context.Context, keys []string) ([][]*graphModels.Task, []error) {
		tasks, err := service.GetTasksGroupedByCreatorId(ctx, keys)
		if err != nil {
			return nil, []error{err}
		}

		result := make([][]*graphModels.Task, len(keys))
		for i, key := range keys {
			result[i] = lo.Map(tasks[key], func(item *models.Task, _ int) *graphModels.Task {
				return new(models.TaskToGraphql(item))
			})
		}
		return result, nil
	}
}

func newTasklistMembersBatcher(service services.TasklistMembersService) MappedBatcher[*graphModels.User] {
	return func(ctx context.Context, keys []string) ([][]*graphModels.User, []error) {
		tasks, err := service.GetUsersGroupedByListId(ctx, keys)
		if err != nil {
			return nil, []error{err}
		}

		result := make([][]*graphModels.User, len(keys))
		for i, key := range keys {
			result[i] = lo.Map(tasks[key], func(item *models.User, _ int) *graphModels.User {
				return new(models.UserToGraphql(item))
			})
		}
		return result, nil
	}
}

func newTasklistTasksBatcher(service services.TaskService) MappedBatcher[*graphModels.Task] {
	return func(ctx context.Context, keys []string) ([][]*graphModels.Task, []error) {
		tasks, err := service.GetTasksGroupedByListId(ctx, keys)
		if err != nil {
			return nil, []error{err}
		}

		result := make([][]*graphModels.Task, len(keys))
		for i, key := range keys {
			result[i] = lo.Map(tasks[key], func(item *models.Task, _ int) *graphModels.Task {
				return new(models.TaskToGraphql(item))
			})
		}
		return result, nil
	}
}

func newUserMemberInTasklistsBatcher(service services.TasklistMembersService) MappedBatcher[*graphModels.Tasklist] {
	return func(ctx context.Context, keys []string) ([][]*graphModels.Tasklist, []error) {
		lists, err := service.GetListsGroupedByMemberId(ctx, keys)
		if err != nil {
			return nil, []error{err}
		}

		result := make([][]*graphModels.Tasklist, len(keys))
		for i, key := range keys {
			result[i] = lo.Map(lists[key], func(item *models.TaskList, _ int) *graphModels.Tasklist {
				return new(models.TaskListToGraphql(item))
			})
		}
		return result, nil
	}
}
