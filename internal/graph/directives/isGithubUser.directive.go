package directives

import (
	"context"
	"fmt"
	"net/http"
	"todo-sap-onboarding/internal/auth"
	"todo-sap-onboarding/internal/middleware"

	"github.com/99designs/gqlgen/graphql"
)

func IsGithubUserDirective(ctx context.Context, _ any, next graphql.Resolver) (res any, err error) {
	req, ok := ctx.Value(middleware.RequestContextKey).(*http.Request)
	if !ok {
		return nil, fmt.Errorf("request not found in context")
	}

	authHeader := req.Header.Get("authorization")
	if authHeader == "" {
		return nil, fmt.Errorf("access denied: missing authorization header")
	}

	user, err := auth.VerifyRequest(ctx, authHeader)
	if err != nil {
		return nil, fmt.Errorf("access denied: missing github user info from request context")
	}

	return next(context.WithValue(ctx, middleware.GitHubUserKey, user))
}
