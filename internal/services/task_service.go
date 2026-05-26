package services

import (
	"context"
	"errors"
	"todo-sap-onboarding/internal/models"
)

type taskRepository interface {
	Create(task models.Task) error
}

type taskListTasksRepository interface {
	GetByID(id string) (models.TaskList, error)
}

type userTasksRepository interface {
	GetByEmail(email string) (models.User, error)
}

type TaskService struct {
	taskRepo taskRepository
	listRepo taskListTasksRepository
	userRepo userTasksRepository
}

func NewTaskService(tr taskRepository, lr taskListTasksRepository, ur userTasksRepository) *TaskService {
	return &TaskService{
		taskRepo: tr,
		listRepo: lr,
		userRepo: ur,
	}
}

func (s *TaskService) AddTask(ctx context.Context, listID, title, requesterEmail string) (models.Task, error) {
	list, err := s.listRepo.GetByID(listID)
	if err != nil {
		return models.Task{}, err
	}

	user, _ := s.userRepo.GetByEmail(requesterEmail)

	if !s.canModify(list, user) {
		return models.Task{}, errors.New("cannot add tasks: you are not a member of this list")
	}
	//
	//id := uuid.New().String()
	//task := models.Task{
	//	ID:          id,
	//	ListID:      listID,
	//	Title:       title,
	//	IsCompleted: false,
	//}
	//
	//err = s.taskRepo.Create(task)
	return models.Task{}, err
}

func (s *TaskService) canModify(list models.TaskList, user models.User) bool {
	//if user.IsAdmin || list.OwnerEmail == user.Email {
	//	return true
	//}
	//for _, m := range list.MemberEmails {
	//	if m == user.Email {
	//		return true
	//	}
	//}
	return false
}
