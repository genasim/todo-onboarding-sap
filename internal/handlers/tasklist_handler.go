package handlers

import (
	"encoding/json"
	"net/http"
	"todo-sap-onboarding/internal/services"
)

type TaskListHandler struct {
	svc         *services.TaskListService
	taskService *services.TaskService
}

func NewTaskListHandler(taskListService *services.TaskListService, taskService *services.TaskService) *TaskListHandler {
	return &TaskListHandler{
		svc:         taskListService,
		taskService: taskService,
	}
}

func (h *TaskListHandler) CreateList(w http.ResponseWriter, r *http.Request) {
	var req CreateListRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request payload")
		return
	}

	list, err := h.svc.CreateList(r.Context(), req.Title, req.Description, req.OwnerID)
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

func (h *TaskListHandler) AddMemberToList(w http.ResponseWriter, r *http.Request) {
	listID := r.PathValue("listId")
	var req AddMemberRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request payload")
		return
	}

	err := h.svc.AddMember(r.Context(), listID, req.Email)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondWithJSON(w, http.StatusOK, map[string]string{"message": "Member added successfully"})
}

func (h *TaskListHandler) GetTasksForList(w http.ResponseWriter, r *http.Request) {
	listID := r.PathValue("listId")
	tasks, err := h.taskService.GetTasksForList(r.Context(), listID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}
	respondWithJSON(w, http.StatusOK, tasks)
}

func (h *TaskListHandler) AddTaskToList(w http.ResponseWriter, r *http.Request) {
	listID := r.PathValue("listId")

	var req struct {
		TaskId string `json:"task_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request payload")
		return
	}

	err := h.taskService.AddTaskToList(r.Context(), listID, req.Title, req.Description)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondWithJSON(w, http.StatusCreated, "")
}

func (h *TaskListHandler) RemoveTaskFromList(w http.ResponseWriter, r *http.Request) {
	taskID := r.PathValue("taskId")

	err := h.taskService.RemoveTaskFromList(r.Context(), taskID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondWithJSON(w, http.StatusOK, map[string]string{"message": "Task removed successfully"})
}

func (h *TaskListHandler) GetListMembers(w http.ResponseWriter, r *http.Request) {
	listID := r.PathValue("listId")
	members, err := h.svc.GetListUsers(r.Context(), listID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}
	respondWithJSON(w, http.StatusOK, members)
}

func (h *TaskListHandler) RemoveMemberFromList(w http.ResponseWriter, r *http.Request) {
	listID := r.PathValue("listId")
	userID := r.PathValue("userId")

	err := h.svc.RemoveMemberFromList(r.Context(), listID, userID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondWithJSON(w, http.StatusOK, map[string]string{"message": "Member removed successfully"})
}
