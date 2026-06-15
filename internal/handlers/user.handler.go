package handlers

import (
	"encoding/json"
	"net/http"
	"todo-sap-onboarding/internal/auth"
	"todo-sap-onboarding/internal/middleware"
	"todo-sap-onboarding/internal/models"
	"todo-sap-onboarding/internal/services"
)

type UserHandler struct {
	service services.UserService
}

func NewUserHandler(service services.UserService) *UserHandler {
	return &UserHandler{service: service}
}

func (h *UserHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
	githubUser, ok := r.Context().Value(middleware.GitHubUserKey).(*auth.GitHubUser)
	if !ok || githubUser == nil {
		respondWithError(w, http.StatusBadRequest, "Could not retrieve Github user info from request")
		return
	}

	user, err := h.service.CreateUser(r.Context(), githubUser.Username, githubUser.Email)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}
	respondWithJSON(w, http.StatusCreated, user)
}

func (h *UserHandler) GetUser(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	fetchById(w, func() (*models.User, error) {
		return h.service.GetUser(r.Context(), id)
	})
}

func (h *UserHandler) GetAllUsers(w http.ResponseWriter, r *http.Request) {
	fetchAll(w, func() ([]*models.User, error) {
		return h.service.GetUsers(r.Context())
	})
}

func (h *UserHandler) UpdateUser(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	var userDto models.UserDto
	if err := json.NewDecoder(r.Body).Decode(&userDto); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	user := models.User{
		Email: userDto.Email,
		Name:  userDto.Name,
		ID:    id,
	}
	if err := h.service.UpdateUser(r.Context(), user); err != nil {
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}
	respondWithJSON(w, http.StatusNoContent, "")
}

func (h *UserHandler) DeleteUser(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	deleteById(w, func() (string, error) {
		return h.service.DeleteUser(r.Context(), id)
	}, "User deleted successfully")
}
