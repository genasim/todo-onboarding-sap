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
