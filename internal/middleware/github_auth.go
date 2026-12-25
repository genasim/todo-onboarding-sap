package middleware

import (
	"context"
	"net/http"
	"todo-sap-onboarding/internal/auth"
)

const GitHubUserKey contextKey = "github_user"

func GithubAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/health" {
			next.ServeHTTP(w, r.WithContext(r.Context()))
			return
		}

		token := r.Header.Get("Authorization")
		if token == "" {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}

		user, err := auth.VerifyRequest(r.Context(), token)
		if err != nil {
			http.Error(w, err.Error(), http.StatusUnauthorized)
			return
		}

		ctx := context.WithValue(r.Context(), GitHubUserKey, user)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
