package directives

import (
	"context"
	"errors"
	"fmt"
	"todo-sap-onboarding/internal/models"
	"todo-sap-onboarding/internal/services"

	"github.com/99designs/gqlgen/graphql"
)

func IsMemberDirective(service services.TasklistMembersService) Directive {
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

		isMember, err := service.IsUserMemberOfList(ctx, listID, user.ID)
		if err != nil {
			return nil, fmt.Errorf("tasklist with id %s not found", listID)
		}

		if !isMember {
			return nil, errors.New("user is not a member of tasklist")
		}
		return next(ctx)
	}
}
