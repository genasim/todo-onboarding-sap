package middleware

import (
	"context"
	"net/http"
)

type contextKey string

const (
	RequestContextKey = contextKey("request")
)

func HttpContext(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := context.WithValue(r.Context(), RequestContextKey, r)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
