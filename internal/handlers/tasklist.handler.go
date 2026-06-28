package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"todo-sap-onboarding/internal/auth"
	"todo-sap-onboarding/internal/middleware"
	"todo-sap-onboarding/internal/models"
	"todo-sap-onboarding/internal/services"

	"github.com/samber/lo"
)

type TaskListHandler struct {
	svc                    services.TaskListService
	taskService            services.TaskService
	tasklistMembersService services.TasklistMembersService
	userService            services.UserService
}

func NewTaskListHandler(taskListService services.TaskListService, taskService services.TaskService,
	tasklistMembersService services.TasklistMembersService, userService services.UserService) *TaskListHandler {
	return &TaskListHandler{
		svc:                    taskListService,
		taskService:            taskService,
		tasklistMembersService: tasklistMembersService,
		userService:            userService,
	}
}

func (h *TaskListHandler) CreateList(w http.ResponseWriter, r *http.Request) {
	var req CreateListRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request payload")
		return
	}
	user := r.Context().Value(middleware.GitHubUserKey).(*auth.GitHubUser)

	var err error
	defer func() {
		if err != nil {
			respondWithError(w, http.StatusInternalServerError, err.Error())
		}
	}()
	list, err := h.svc.CreateList(r.Context(), req.Title, req.Description, user.Email)
	if err != nil {
		return
	}
	err = h.tasklistMembersService.AddUserToList(r.Context(), list.ID, list.OwnerID)
	if err != nil {
		return
	}

	users, err := h.tasklistMembersService.GetListMembers(r.Context(), list.ID)
	if err != nil {
		return
	}
	list.Members = users

	tasks, err := h.taskService.GetTasksForList(r.Context(), list.ID)
	if err != nil {
		return
	}
	list.Tasks = tasks

	respondWithJSON(w, http.StatusCreated, list)
}

func (h *TaskListHandler) GetTasklist(w http.ResponseWriter, r *http.Request) {
	listID := r.PathValue("id")
	fetchById(w, func() (*models.TaskList, error) {
		list, err := h.svc.GetList(r.Context(), listID)
		if err != nil {
			return nil, fmt.Errorf("could not fetch tasklist data: %w", err)
		}

		listMembers, err := h.tasklistMembersService.GetListMembers(r.Context(), list.ID)
		if err != nil {
			return nil, fmt.Errorf("could not fetch members for tasklist with id %s: %w", list.ID, err)
		}
		list.Members = listMembers

		listTasks, err := h.taskService.GetTasksForList(r.Context(), list.ID)
		if err != nil {
			return nil, fmt.Errorf("could not fetch tasks for tasklist with id %s: %w", list.ID, err)
		}
		list.Tasks = listTasks

		return list, err
	})
}

func (h *TaskListHandler) GetAllLists(w http.ResponseWriter, r *http.Request) {
	fetchAll(w, func() ([]*models.TaskList, error) {
		lists, err := h.svc.GetLists(r.Context())
		if err != nil {
			return nil, fmt.Errorf("could not fetch tasklists data: %w", err)
		}
		listIDs := lo.Map(lists, func(item *models.TaskList, _ int) string {
			return item.ID
		})

		members, err := h.tasklistMembersService.GetUsersGroupedByListId(r.Context(), listIDs)
		if err != nil {
			return nil, fmt.Errorf("could not fetch members for tasklists: %w", err)
		}

		tasks, err := h.taskService.GetTasksGroupedByListId(r.Context(), listIDs)
		if err != nil {
			return nil, fmt.Errorf("could not fetch tasks for tasklists: %w", err)
		}

		for i, list := range lists {
			lists[i].Members = members[list.ID]
			lists[i].Tasks = tasks[list.ID]
		}

		return lists, nil
	})
}

func (h *TaskListHandler) DeleteTaskList(w http.ResponseWriter, r *http.Request) {
	listID := r.PathValue("id")
	gitHubUser := r.Context().Value(middleware.GitHubUserKey).(*auth.GitHubUser)

	user, err := h.userService.GetUserByEmail(r.Context(), gitHubUser.Email)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Could not delete tasklist; could not confirm user")
		return
	}
	list, err := h.svc.GetList(r.Context(), listID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Could not delete tasklist; could not get list")
		return
	}

	if list.OwnerID != user.ID {
		respondWithError(w, http.StatusForbidden, "Forbidden; cannot delete task list of which you are not the owner")
		return
	}

	deleteById(w, func() (string, error) {
		return h.svc.DeleteList(r.Context(), listID)
	}, "Task list deleted successfully")
}

func (h *TaskListHandler) AddMemberToList(w http.ResponseWriter, r *http.Request) {
	listID := r.PathValue("listId")
	var req AddMemberRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request payload")
		return
	}

	err := h.tasklistMembersService.AddUserToList(r.Context(), listID, req.UserId)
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

func (h *TaskListHandler) GetListMembers(w http.ResponseWriter, r *http.Request) {
	listID := r.PathValue("listId")
	members, err := h.tasklistMembersService.GetListMembers(r.Context(), listID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}
	respondWithJSON(w, http.StatusOK, members)
}

func (h *TaskListHandler) RemoveMemberFromList(w http.ResponseWriter, r *http.Request) {
	listID := r.PathValue("listId")
	userID := r.PathValue("userId")

	err := h.tasklistMembersService.RemoveUserFromList(r.Context(), listID, userID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondWithJSON(w, http.StatusOK, map[string]string{"message": "Member removed successfully"})
}
