package middleware

import (
	"fmt"
	"net/http"
	"time"
)

type responseRecorder struct {
	http.ResponseWriter
	statusCode int
}

func (rec *responseRecorder) WriteHeader(code int) {
	rec.statusCode = code
	rec.ResponseWriter.WriteHeader(code)
}

func (rec *responseRecorder) Write(b []byte) (int, error) {
	if rec.statusCode == 0 {
		rec.statusCode = http.StatusOK // Go defaults to 200 if WriteHeader wasn't called
	}
	return rec.ResponseWriter.Write(b)
}

func WithLogger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		start := time.Now()
		now := time.Now().Format("2006-01-02:15.04.05")

		rec := &responseRecorder{
			ResponseWriter: writer,
			statusCode:     http.StatusOK,
		}

		fmt.Printf("[%s] %s %s ", now, request.Method, request.URL.Path)
		next.ServeHTTP(rec, request)
		duration := time.Since(start)
		fmt.Printf(" -> %d (%s)\n", rec.statusCode, duration)
	})
}
