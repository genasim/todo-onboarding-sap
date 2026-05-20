package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"todo-sap-onboarding/internal/services"
)

type TaskListHandler struct {
	svc *services.TaskListService
}

func NewTaskListHandler(svc *services.TaskListService) *TaskListHandler {
	return &TaskListHandler{svc: svc}
}

func (h *TaskListHandler) CreateList(w http.ResponseWriter, r *http.Request) {
	fmt.Println(r.Header.Get("Authorization"))
	requesterEmail := getRequesterEmail(r)
	if requesterEmail == "" {
		respondWithError(w, http.StatusUnauthorized, "Authentication required")
		return
	}

	var req CreateListRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request payload")
		return
	}

	list, err := h.svc.CreateList(r.Context(), req.Name, requesterEmail)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondWithJSON(w, http.StatusCreated, list)
}

func (h *TaskListHandler) GetList(w http.ResponseWriter, r *http.Request) {
	requesterEmail := getRequesterEmail(r)
	listID := r.PathValue("id")

	list, err := h.svc.GetList(r.Context(), listID, requesterEmail)
	if err != nil {
		respondWithError(w, http.StatusForbidden, err.Error())
		return
	}

	respondWithJSON(w, http.StatusOK, list)
}

func (h *TaskListHandler) AddMember(w http.ResponseWriter, r *http.Request) {
	requesterEmail := getRequesterEmail(r)
	listID := r.PathValue("id")

	var req AddMemberRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request payload")
		return
	}

	err := h.svc.AddMember(r.Context(), listID, requesterEmail, req.Email)
	if err != nil {
		respondWithError(w, http.StatusForbidden, err.Error())
		return
	}

	respondWithJSON(w, http.StatusOK, map[string]string{"message": "Member added successfully"})
}
