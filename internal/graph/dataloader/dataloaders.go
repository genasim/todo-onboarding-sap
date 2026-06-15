package dataloaders

import (
	"context"
	"fmt"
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
	return newEntityBatcher(service.GetUsersByIDs, models.UserToGraphql)
}

func newTaskBatcher(service services.TaskService) Batcher[*graphModels.Task] {
	return newEntityBatcher(service.GetTasksBulkedByIDs, models.TaskToGraphql)
}

func newTasklistBatcher(service services.TaskListService) Batcher[*graphModels.Tasklist] {
	return newEntityBatcher(service.GetListsBulkedByIDs, models.TaskListToGraphql)
}

func newUserTasksBatcher(service services.TaskService) MappedBatcher[*graphModels.Task] {
	return newEntityMappedBatcher(service.GetTasksGroupedByCreatorId, models.TaskToGraphql)
}

func newTasklistMembersBatcher(service services.TasklistMembersService) MappedBatcher[*graphModels.User] {
	return newEntityMappedBatcher(service.GetUsersGroupedByListId, models.UserToGraphql)
}

func newTasklistTasksBatcher(service services.TaskService) MappedBatcher[*graphModels.Task] {
	return newEntityMappedBatcher(service.GetTasksGroupedByListId, models.TaskToGraphql)
}

func newUserMemberInTasklistsBatcher(service services.TasklistMembersService) MappedBatcher[*graphModels.Tasklist] {
	return newEntityMappedBatcher(service.GetListsGroupedByMemberId, models.TaskListToGraphql)
}

func newEntityBatcher[Entity models.Identifiable, GraphModel any](
	bulkFetcher func(ctx context.Context, keys []string) ([]Entity, error),
	converter func(Entity) GraphModel,
) Batcher[*GraphModel] {
	return func(ctx context.Context, keys []string) ([]*GraphModel, []error) {
		entities, err := bulkFetcher(ctx, keys)
		if err != nil {
			errors := make([]error, len(keys))
			for i := range keys {
				errors[i] = err
			}
			return nil, errors
		}

		entitiesById := lo.KeyBy(entities, func(u Entity) string {
			return u.GetID()
		})

		result := make([]*GraphModel, len(keys))
		errors := make([]error, len(keys))
		for i, key := range keys {
			if task, ok := entitiesById[key]; ok {
				result[i] = new(converter(task))
			} else {
				errors[i] = fmt.Errorf("task with id '%s' not found", key)
			}
		}
		return result, errors
	}
}

func newEntityMappedBatcher[Entity any, GraphModel any](
	groupedFetcher func(ctx context.Context, keys []string) (map[string][]*Entity, error),
	converter func(*Entity) GraphModel,
) MappedBatcher[*GraphModel] {
	return func(ctx context.Context, keys []string) ([][]*GraphModel, []error) {
		entities, err := groupedFetcher(ctx, keys)
		if err != nil {
			return nil, []error{err}
		}

		result := make([][]*GraphModel, len(keys))
		for i, key := range keys {
			result[i] = lo.Map(entities[key], func(item *Entity, _ int) *GraphModel {
				return new(converter(item))
			})
		}
		return result, nil
	}
}
