package directives

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"todo-sap-onboarding/internal/auth"
	"todo-sap-onboarding/internal/middleware"
	"todo-sap-onboarding/internal/services"

	"github.com/99designs/gqlgen/graphql"
)

type contextKey string

const UserContextKey = contextKey("user-context-key")

func AuthDirective(service services.UserService) Directive {
	return func(ctx context.Context, obj any, next graphql.Resolver) (res any, err error) {
		req, ok := ctx.Value(middleware.RequestContextKey).(*http.Request)
		if !ok {
			return nil, fmt.Errorf("request not found in context")
		}

		authHeader := req.Header.Get("authorization")
		if authHeader == "" {
			return nil, fmt.Errorf("access denied: missing authorization header")
		}

		githubUser, err := auth.VerifyRequest(ctx, authHeader)
		if err != nil {
			return nil, fmt.Errorf("access denied: missing github user info from request context")
		}

		user, err := service.GetUserByEmail(ctx, githubUser.Email)
		if err != nil {
			log.Default().Println(err)
			return nil, errors.New("could not fetch context info for user")
		}

		return next(context.WithValue(ctx, UserContextKey, user))
	}
}
