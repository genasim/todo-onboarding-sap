package handlers

import "net/http"

func Health(w http.ResponseWriter, r *http.Request) {
	respondWithJSON(w, http.StatusOK, "Worst service ever! Want my money back! Now! Fixed image? :(")
}
