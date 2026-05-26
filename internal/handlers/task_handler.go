package handlers

import (
	"net/http"
	"todo-sap-onboarding/internal/services"
)

type TaskHandler struct {
	svc *services.TaskService
}

func NewTaskHandler(svc *services.TaskService) *TaskHandler {
	return &TaskHandler{svc: svc}
}

func (h *TaskHandler) CreateTask(w http.ResponseWriter, r *http.Request) {
	//requesterEmail := getRequesterEmail(r)
	//listID := r.PathValue("id")
	//
	//var req tasklists.AddTaskRequest
	//if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
	//	RespondWithError(w, http.StatusBadRequest, "Invalid request payload")
	//	return
	//}
	//
	//task, err := h.svc.AddTask(r.Context(), listID, req.Title, requesterEmail)
	//if err != nil {
	//	RespondWithError(w, http.StatusForbidden, err.Error())
	//	return
	//}
	//
	//RespondWithJSON(w, http.StatusCreated, task)
	panic("implement me")
}
