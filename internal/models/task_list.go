package models

import (
	"todo-sap-onboarding/internal/graph/model"
)

type TaskListDto struct {
	Title       string   `json:"title"`
	Description string   `json:"description"`
	OwnerID     string   `json:"owner_id"`
	MemberIDs   []string `json:"member_ids"`
}

type TaskList struct {
	ID          string  `json:"id"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	OwnerID     string  `json:"owner_id"`
	Members     []*User `json:"members"`
	Tasks       []*Task `json:"tasks"`
}

func (t TaskList) GetID() string {
	return t.ID
}

func NewTaskListDto(title, description, ownerID string) *TaskListDto {
	if title == "" || ownerID == "" {
		return nil
	}

	return &TaskListDto{
		Title:       title,
		Description: description,
		OwnerID:     ownerID,
		MemberIDs:   []string{},
	}
}

func TaskListToGraphql(tasklist *TaskList) model.Tasklist {
	var description *string = nil
	if tasklist.Description != "" {
		description = &tasklist.Description
	}
	return model.Tasklist{
		ID:          tasklist.ID,
		OwnerID:     tasklist.OwnerID,
		Title:       tasklist.Title,
		Description: description,
	}
}
