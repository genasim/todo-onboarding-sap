package middleware

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

type contextKey string

const GitHubUserKey contextKey = "github_user"

type GitHubUser struct {
	Login string `json:"login"`
	ID    int64  `json:"id"`
	Email string `json:"email"`
}

func GithubAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			http.Error(w, "Missing github authorization token", http.StatusUnauthorized)
			return
		}

		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
			http.Error(w, "Invalid authorization header format", http.StatusUnauthorized)
			return
		}
		code := parts[1]

		githubReq, err := http.NewRequestWithContext(r.Context(), "GET", "https://api.github.com/user", nil)
		if err != nil {
			http.Error(w, "Internal server error; could not verify GitHub token validity", http.StatusInternalServerError)
			return
		}
		githubReq.Header.Set("Authorization", "Bearer "+code)

		resp, err := http.DefaultClient.Do(githubReq)
		if err != nil {
			http.Error(w, "Failed to validate token with GitHub", http.StatusBadGateway)
			return
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			http.Error(w, "Invalid github authorization token", http.StatusUnauthorized)
			return
		}

		var user GitHubUser
		if err := json.NewDecoder(resp.Body).Decode(&user); err != nil {
			http.Error(w, "Failed to parse GitHub user data", http.StatusInternalServerError)
			return
		}
		fmt.Println(user)

		ctx := context.WithValue(r.Context(), GitHubUserKey, user)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
