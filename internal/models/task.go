package models

import (
	"strings"

	"github.com/google/uuid"
)

type Task struct {
	ID          string `json:"id"`
	ListID      string `json:"list_id"` // Foreign key to TodoList
	Title       string `json:"title"`
	Description string `json:"description"`
	IsCompleted bool   `json:"is_completed"`
}

func NewTodo(title, description, listID string, isCompleted bool) *Task {
	if strings.Compare(title, "") == 0 {
		return nil
	}

	if strings.Compare(listID, "") == 0 {
		return nil
	}

	id := uuid.New().String()
	return &Task{
		ID:          id,
		ListID:      listID,
		Title:       title,
		Description: description,
		IsCompleted: isCompleted,
	}
}
