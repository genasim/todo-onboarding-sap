package services

import (
	"context"
	"errors"
	"todo-sap-onboarding/internal/models"
)

type taskListRepository interface {
	Create(ctx context.Context, list models.TaskList) error
	GetByID(ctx context.Context, id string) (models.TaskList, error)
	Update(ctx context.Context, list models.TaskList) error
}
type userTasklistRepository interface {
	GetByEmail(ctx context.Context, email string) (models.User, error)
}

type TaskListService struct {
	listRepo taskListRepository
	userRepo userTasklistRepository
}

func NewTaskListService(lr taskListRepository, ur userTasklistRepository) *TaskListService {
	return &TaskListService{
		listRepo: lr,
		userRepo: ur,
	}
}

func (s *TaskListService) CreateList(ctx context.Context, name, ownerEmail string) (models.TaskList, error) {
	newList := models.TaskList{
		ID:           "gen-uuid-here",
		Name:         name,
		OwnerEmail:   ownerEmail,
		MemberEmails: []string{},
	}
	err := s.listRepo.Create(ctx, newList)
	return newList, err
}

func (s *TaskListService) AddMember(ctx context.Context, listID, requesterEmail, newMemberEmail string) error {
	list, err := s.listRepo.GetByID(ctx, listID)
	if err != nil {
		return err
	}

	requester, _ := s.userRepo.GetByEmail(ctx, requesterEmail)

	if list.OwnerEmail != requesterEmail && !requester.IsAdmin {
		return errors.New("permission denied: only the owner or an admin can add members")
	}

	list.MemberEmails = append(list.MemberEmails, newMemberEmail)
	return s.listRepo.Update(ctx, list)
}

func (s *TaskListService) GetList(ctx context.Context, listID, requesterEmail string) (models.TaskList, error) {
	list, err := s.listRepo.GetByID(ctx, listID)
	if err != nil {
		return models.TaskList{}, err
	}

	requester, _ := s.userRepo.GetByEmail(ctx, requesterEmail)

	if !s.hasAccess(list, requester) {
		return models.TaskList{}, errors.New("access denied")
	}

	return list, nil
}

func (s *TaskListService) hasAccess(list models.TaskList, user models.User) bool {
	if user.IsAdmin || list.OwnerEmail == user.Email {
		return true
	}
	for _, m := range list.MemberEmails {
		if m == user.Email {
			return true
		}
	}
	return false
}
