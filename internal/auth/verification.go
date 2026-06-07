package auth

import "net/http"

func VerifyRequest(r *http.Request) (any, error) {
	// TODO: implement verification logic
	return "test-user", nil
}
