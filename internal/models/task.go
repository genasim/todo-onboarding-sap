package models

import "todo-sap-onboarding/internal/graph/model"

type TaskDto struct {
	ListID       string `json:"list_id"`
	CreatorEmail string `json:"creator_email"`
	Title        string `json:"title"`
	Description  string `json:"description"`
	IsCompleted  bool   `json:"is_completed"`
}

type Task struct {
	ListID      string `json:"list_id"`
	CreatorID   string `json:"creator_id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	IsCompleted bool   `json:"is_completed"`
	ID          string `json:"id"`
}

func (t Task) GetID() string {
	return t.ListID
}

func NewTaskDto(listID, creatorEmail, title, description string, isCompleted bool) *TaskDto {
	if title == "" {
		return nil
	}

	if listID == "" {
		return nil
	}

	if creatorEmail == "" {
		return nil
	}

	return &TaskDto{
		ListID:       listID,
		CreatorEmail: creatorEmail,
		Title:        title,
		Description:  description,
		IsCompleted:  isCompleted,
	}
}

func TaskToGraphql(task *Task) model.Task {
	var description *string = nil
	if task.Description != "" {
		description = &task.Description
	}
	return model.Task{
		ID:          task.ID,
		ListID:      task.ListID,
		CreatorID:   task.CreatorID,
		Title:       task.Title,
		Description: description,
		IsCompleted: task.IsCompleted,
	}
}
