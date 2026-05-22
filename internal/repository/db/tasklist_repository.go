package db

import (
	"todo-sap-onboarding/internal/models"

	"github.com/jackc/pgx/v5/pgxpool"
)

type TaskListRepo struct {
	pool *pgxpool.Pool
}

func (r *TaskListRepo) Create(list models.TaskList) error {
	//r.pool.Query()
	return nil
}

func (r *TaskListRepo) GetByID(id string) (models.TaskList, error) {
	return models.TaskList{}, nil
}

func (r *TaskListRepo) Update(list models.TaskList) error {
	return nil
}

func (r *TaskListRepo) Delete(id string) error {
	return nil
}

func (r *TaskListRepo) GetForUser(email string) []models.TaskList {
	return nil
}
