package models

import (
	"strings"
)

type TaskDto struct {
	ListID      string `json:"list_id"`
	CreatorID   string `json:"creator_id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	IsCompleted bool   `json:"is_completed"`
}

type Task struct {
	TaskDto
	ID string `json:"id"`
}

func NewTodoDto(listID, creatorID, title, description string, isCompleted bool) *TaskDto {
	if strings.Compare(title, "") == 0 {
		return nil
	}

	if strings.Compare(listID, "") == 0 {
		return nil
	}

	return &TaskDto{
		ListID:      listID,
		CreatorID:   creatorID,
		Title:       title,
		Description: description,
		IsCompleted: isCompleted,
	}
}
