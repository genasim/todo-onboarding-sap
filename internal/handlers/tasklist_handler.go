package handlers

import (
	"encoding/json"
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
	var req CreateListRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request payload")
		return
	}

	list, err := h.svc.CreateList(r.Context(),
		req.Title, req.Description, "d400d065-cf81-4769-ba80-2142de0a4f24")
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondWithJSON(w, http.StatusCreated, list)
}

func (h *TaskListHandler) GetList(w http.ResponseWriter, r *http.Request) {
	listID := r.PathValue("id")

	list, err := h.svc.GetList(r.Context(), listID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondWithJSON(w, http.StatusOK, list)
}

func (h *TaskListHandler) GetAllLists(w http.ResponseWriter, r *http.Request) {
	lists, err := h.svc.GetLists(r.Context())
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}
	respondWithJSON(w, http.StatusOK, lists)
}

func (h *TaskListHandler) DeleteTaskList(w http.ResponseWriter, r *http.Request) {
	listID := r.PathValue("id")

	deletedId, err := h.svc.DeleteList(r.Context(), listID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondWithJSON(w, http.StatusOK, map[string]string{"deleted_tasklist": deletedId, "message": "Task list deleted successfully"})
}

func (h *TaskListHandler) AddMember(w http.ResponseWriter, r *http.Request) {
	//requesterEmail := getRequesterEmail(r)
	//listID := r.PathValue("id")

	var req AddMemberRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request payload")
		return
	}

	//err := h.svc.AddMember(r.Context(), listID, requesterEmail, req.Email)
	//if err != nil {
	//	respondWithError(w, http.StatusForbidden, err.Error())
	//	return
	//}

	respondWithJSON(w, http.StatusOK, map[string]string{"message": "Member added successfully"})
}
