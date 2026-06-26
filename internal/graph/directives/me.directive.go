package directives

import (
	"context"
	"errors"
	"log"
	"todo-sap-onboarding/internal/auth"
	"todo-sap-onboarding/internal/middleware"
	"todo-sap-onboarding/internal/services"

	"github.com/99designs/gqlgen/graphql"
)

const UserContextKey = "user-context-key"

func MeDirective(service services.UserService) Directive {
	return func(ctx context.Context, obj any, next graphql.Resolver) (res any, err error) {
		gitHubUser, ok := ctx.Value(middleware.GitHubUserKey).(*auth.GitHubUser)
		if gitHubUser == nil {
			return nil, errors.New("unauthorized: missing user in context")
		}
		if !ok {
			return nil, errors.New("invalid user type in context")
		}

		user, err := service.GetUserByEmail(ctx, gitHubUser.Email)
		if err != nil {
			log.Default().Println(err)
			return nil, errors.New("could not fetch context info for user")
		}

		return next(context.WithValue(ctx, UserContextKey, user))
	}
}
