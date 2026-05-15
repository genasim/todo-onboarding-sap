package memory

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"todo-sap-onboarding/internal/models"
)

type TaskRepo struct {
	mu    sync.RWMutex
	tasks map[string]models.Task
}

func NewTaskRepo() *TaskRepo {
	return &TaskRepo{tasks: make(map[string]models.Task)}
}

func (r *TaskRepo) Create(ctx context.Context, task models.Task) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.tasks[task.ID] = task
	return nil
}

func (r *TaskRepo) GetByID(ctx context.Context, id string) (models.Task, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	t, ok := r.tasks[id]
	if !ok {
		return models.Task{}, errors.New("task not found")
	}
	return t, nil
}

func (r *TaskRepo) Update(ctx context.Context, task models.Task) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.tasks[task.ID]; !exists {
		return errors.New("task not found")
	}
	r.tasks[task.ID] = task
	return nil
}

func (r *TaskRepo) Delete(ctx context.Context, id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.tasks == nil {
		return fmt.Errorf("could not delete task from nil in-memory storage")
	}

	delete(r.tasks, id)
	return nil
}

func (r *TaskRepo) ListAll(ctx context.Context) ([]*models.Task, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var results = make([]*models.Task, 0)
	for _, t := range r.tasks {
		results = append(results, &t)
	}

	return results, nil
}

func (r *TaskRepo) GetByListID(ctx context.Context, listID string) []models.Task {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var results []models.Task
	for _, t := range r.tasks {
		if t.ListID == listID {
			results = append(results, t)
		}
	}
	return results
}

func contains(slice []string, val string) bool {
	for _, s := range slice {
		if s == val {
			return true
		}
	}
	return false
}
