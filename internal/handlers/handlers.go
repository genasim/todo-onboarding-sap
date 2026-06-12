package handlers

import (
	"errors"
	"net/http"

	"github.com/jackc/pgx/v5"
)

func fetchById[T any](w http.ResponseWriter, fetcher func() (*T, error)) {
	object, err := fetcher()
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			respondWithError(w, http.StatusNotFound, "could not find object with given id")
			return
		}
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}
	respondWithJSON(w, http.StatusOK, object)
}

func fetchAll[T any](w http.ResponseWriter, fetcher func() ([]*T, error)) {
	list, err := fetcher()
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}
	respondWithJSON(w, http.StatusOK, list)
}

func deleteById(w http.ResponseWriter, deleter func() (string, error), message string) {
	deletedId, err := deleter()
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}
	respondWithJSON(w, http.StatusOK, map[string]string{"id": deletedId, "message": message})
}
