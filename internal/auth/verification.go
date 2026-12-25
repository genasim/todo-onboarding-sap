package auth

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
)

type GitHubUser struct {
	Username string `json:"login"`
	ID       int64  `json:"id"`
	Email    string `json:"email"`
}

var client = http.DefaultClient

func VerifyRequest(ctx context.Context, token string) (*GitHubUser, error) {
	parts := strings.Split(token, " ")
	if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
		return nil, errors.New("invalid authorization header format")
	}
	code := parts[1]

	githubReq, err := http.NewRequestWithContext(ctx, "GET", "https://api.github.com/user", nil)
	if err != nil {
		return nil, fmt.Errorf("could not verify GitHub token validity: %w", err)
	}
	githubReq.Header.Set("Authorization", "Bearer "+code)

	resp, err := client.Do(githubReq)
	if err != nil {
		return nil, fmt.Errorf("failed to validate token with GitHub: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return nil, errors.New("invalid github authorization token")
	}

	var user GitHubUser
	if err := json.NewDecoder(resp.Body).Decode(&user); err != nil {
		return nil, fmt.Errorf("failed to parse GitHub user data: %w", err)
	}

	return &user, nil
}
