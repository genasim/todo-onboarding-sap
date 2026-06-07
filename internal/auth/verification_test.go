package auth

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestVerifyRequest(t *testing.T) {
	t.Run("should return user when token is valid", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			w.Write([]byte(`{"login": "test-user", "id": 123, "email": "test@user.com"}`))
		}))
		defer server.Close()

		req := httptest.NewRequest("GET", "/", nil)
		req.Header.Set("Authorization", "Bearer valid-token")

		http.DefaultClient = server.Client()

		user, err := VerifyRequest(req)
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}

		if user.Username != "test-user" {
			t.Errorf("expected username to be 'test-user', got %s", user.Username)
		}
	})

	t.Run("should return error when token is invalid", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusUnauthorized)
		}))
		defer server.Close()

		req := httptest.NewRequest("GET", "/", nil)
		req.Header.Set("Authorization", "Bearer invalid-token")

		http.DefaultClient = server.Client()

		_, err := VerifyRequest(req)
		if err == nil {
			t.Fatal("expected an error, got nil")
		}
	})

	t.Run("should return error when no token is provided", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/", nil)

		_, err := VerifyRequest(req)
		if err == nil {
			t.Fatal("expected an error, got nil")
		}
	})
}
