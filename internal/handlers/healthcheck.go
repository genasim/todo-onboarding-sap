package handlers

import "net/http"

func Health(w http.ResponseWriter, r *http.Request) {
	respondWithJSON(w, http.StatusOK, "Service is up and working! Healthcheck passes! Another change. With preview deployment logs now!")
}
