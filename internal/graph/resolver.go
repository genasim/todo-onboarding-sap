package graph

import "todo-sap-onboarding/internal/services"

// This file will not be regenerated automatically.
//
// It serves as dependency injection for your app, add any dependencies you require
// here.

type Resolver struct {
	taskService     *services.TaskService
	tasklistService *services.TaskListService
	userService     *services.UserService
}

func (r *Resolver) SetTaskService(s *services.TaskService) {
	r.taskService = s
}

func (r *Resolver) SetTasklistService(s *services.TaskListService) {
	r.tasklistService = s
}

func (r *Resolver) SetUserService(s *services.UserService) {
	r.userService = s
}
