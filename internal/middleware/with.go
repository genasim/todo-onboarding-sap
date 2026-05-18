package middleware

import "net/http"

type middleware = func(handler http.Handler) http.Handler

func With(handler http.Handler, middleware ...middleware) http.Handler {
	if handler == nil {
		return nil
	}

	for _, next := range middleware {
		if next != nil {
			handler = next(handler)
		}
	}
	return handler
}
