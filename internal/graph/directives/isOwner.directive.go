package directives

import (
	"context"
	"errors"
	"fmt"
	"todo-sap-onboarding/internal/models"
	"todo-sap-onboarding/internal/services"

	"github.com/99designs/gqlgen/graphql"
)

func IsOwnerDirective(tasklistService services.TaskListService) Directive {
	return func(ctx context.Context, _ any, next graphql.Resolver) (res any, err error) {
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

		user, ok := ctx.Value(UserContextKey).(*models.User)
		if !ok {
			return nil, errors.New("invalid user type in context")
		}

		isOwner, err := tasklistService.IsUserOwner(ctx, listID, user.ID)
		if err != nil {
			return nil, fmt.Errorf("tasklist with id %s not found", listID)
		}

		if !isOwner {
			return nil, errors.New("user is not owner of tasklist")
		}
		return next(ctx)
	}
}
