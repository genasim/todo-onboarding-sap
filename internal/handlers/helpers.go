package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
)

func respondWithJSON(w http.ResponseWriter, status int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func respondWithError(w http.ResponseWriter, status int, message string) {
	if status < 400 {
		panic(fmt.Sprintf("invalid status code %d; http errors have codes >=400", status))
	}
	respondWithJSON(w, status, map[string]string{"error": message})
}
