package graph

import "todo-sap-onboarding/internal/services"

// This file will not be regenerated automatically.
//
// It serves as dependency injection for your app, add any dependencies you require
// here.

type Resolver struct {
	taskService            services.TaskService
	tasklistService        services.TaskListService
	userService            services.UserService
	tasklistMembersService services.TasklistMembersService
}

func (r *Resolver) SetTaskService(s services.TaskService) {
	if s == nil {
		panic("cannot set nil TaskService to Resolver")
	}
	r.taskService = s
}

func (r *Resolver) SetTasklistService(s services.TaskListService) {
	if s == nil {
		panic("cannot set nil TasklistService to Resolver")
	}
	r.tasklistService = s
}

func (r *Resolver) SetUserService(s services.UserService) {
	if s == nil {
		panic("cannot set nil UserService to Resolver")
	}
	r.userService = s
}

func (r *Resolver) SetTasklistMembersService(s services.TasklistMembersService) {
	if s == nil {
		panic("cannot set nil TasklistMembersService to Resolver")
	}
	r.tasklistMembersService = s
}
