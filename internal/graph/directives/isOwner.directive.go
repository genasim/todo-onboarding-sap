package directives

import (
	"context"
	"errors"
	"fmt"
	"todo-sap-onboarding/internal/auth"
	"todo-sap-onboarding/internal/services"

	"todo-sap-onboarding/internal/middleware"

	"github.com/99designs/gqlgen/graphql"
)

func IsOwnerDirective(tasklistService services.TaskListService) Directive {
	return func(ctx context.Context, _ any, next graphql.Resolver) (res any, err error) {
		gitHubUser, ok := ctx.Value(middleware.GitHubUserKey).(*auth.GitHubUser)
		if gitHubUser == nil {
			return nil, errors.New("unauthorized: missing user in context")
		}
		if !ok {
			return nil, errors.New("invalid user type in context")
		}

		fieldCtx := graphql.GetFieldContext(ctx)
		if fieldCtx == nil {
			return nil, errors.New("field context is nil")
		}

		var listID string
		if arg, ok := fieldCtx.Args["listID"].(string); ok {
			listID = arg
		} else {
			return nil, errors.New("bad request: missing listID argument")
		}

		isOwner, err := tasklistService.IsUserOwner(ctx, listID, gitHubUser.Email)
		if err != nil {
			return nil, fmt.Errorf("tasklist with id %s not found", listID)
		}

		if !isOwner {
			return nil, errors.New("user is not owner of tasklist")
		}
		return next(ctx)
	}
}
