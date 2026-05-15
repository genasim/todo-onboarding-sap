package memory

import (
	"context"
	"errors"
	"sync"
	"todo-sap-onboarding/internal/models"
)

type ListId = string

type TaskListRepo struct {
	mu    sync.RWMutex
	lists map[string]models.TaskList
}

func NewTaskListRepo() *TaskListRepo {
	return &TaskListRepo{lists: make(map[string]models.TaskList)}
}

func (r *TaskListRepo) Create(ctx context.Context, list models.TaskList) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.lists[list.ID] = list
	return nil
}

func (r *TaskListRepo) GetByID(ctx context.Context, id string) (models.TaskList, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	list, ok := r.lists[id]
	if !ok {
		return models.TaskList{}, errors.New("list not found")
	}
	return list, nil
}

func (r *TaskListRepo) Update(ctx context.Context, list models.TaskList) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.lists[list.ID]; !exists {
		return errors.New("list not found")
	}
	r.lists[list.ID] = list
	return nil
}

func (r *TaskListRepo) Delete(ctx context.Context, id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.lists, id)
	return nil
}

func (r *TaskListRepo) GetForUser(ctx context.Context, email string) []models.TaskList {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var results []models.TaskList
	for _, l := range r.lists {
		if l.OwnerEmail == email || contains(l.MemberEmails, email) {
			results = append(results, l)
		}
	}
	return results
}
