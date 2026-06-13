package middleware

import (
	"context"
	"net/http"
	dataloaders "todo-sap-onboarding/internal/graph/dataloader"
	"todo-sap-onboarding/internal/services"
)

type ctxKey string

const (
	LoadersKey = ctxKey("dataloaders")
)

func Dataloaders(taskService services.TaskService, tasklistService services.TaskListService, userService services.UserService) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			loaders := dataloaders.NewLoaders(taskService, tasklistService, userService)
			ctx := context.WithValue(r.Context(), LoadersKey, loaders)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
