package handlers

import (
	"encoding/json"
	"net/http"
	"todo-sap-onboarding/internal/models"
	"todo-sap-onboarding/internal/services"
)

type TaskHandler struct {
	service services.TaskService
}

func NewTaskHandler(service services.TaskService) *TaskHandler {
	return &TaskHandler{service: service}
}

func (h *TaskHandler) CreateTask(w http.ResponseWriter, r *http.Request) {
	var req CreateTaskRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request payload")
		return
	}
	listID := r.PathValue("listId")

	task, err := h.service.CreateTask(r.Context(), req.Title, listID, req.CreatorID, req.Description)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondWithJSON(w, http.StatusCreated, task)
}

func (h *TaskHandler) GetTask(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	fetchById(w, func() (*models.Task, error) {
		return h.service.GetTask(r.Context(), id)
	})
}

func (h *TaskHandler) UpdateTask(w http.ResponseWriter, r *http.Request) {
	var task models.Task
	if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
		respondWithError(w, http.StatusUnprocessableEntity, "Invalid request payload")
		return
	}

	if err := h.service.UpdateTask(r.Context(), &task); err != nil {
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondWithJSON(w, http.StatusOK, task)
}

func (h *TaskHandler) DeleteTask(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	deleteById(w, func() (string, error) {
		return h.service.DeleteTask(r.Context(), id)
	}, "Task deleted successfully")
}

func (h *TaskHandler) GetTasks(w http.ResponseWriter, r *http.Request) {
	fetchAll(w, func() ([]*models.Task, error) {
		return h.service.GetTasks(r.Context())
	})
}

func (h *TaskHandler) GetTasksForList(w http.ResponseWriter, r *http.Request) {
	listId := r.PathValue("listId")
	tasks, err := h.service.GetTasksForList(r.Context(), listId)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}
	respondWithJSON(w, http.StatusOK, tasks)
}

func (h *TaskHandler) GetTasksForUser(w http.ResponseWriter, r *http.Request) {
	userId := r.PathValue("id")
	tasks, err := h.service.GetTasksForUser(r.Context(), userId)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}
	respondWithJSON(w, http.StatusOK, tasks)
}
