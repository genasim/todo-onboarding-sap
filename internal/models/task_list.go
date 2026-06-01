package models

import "todo-sap-onboarding/internal/graph/model"

type TaskListDto struct {
	Title       string   `json:"title"`
	Description string   `json:"description"`
	OwnerID     string   `json:"owner_id"`
	MemberIDs   []string `json:"member_ids"`
}

type TaskList struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	OwnerID     string `json:"owner_id"`
	Members     []User `json:"members"`
	Tasks       []Task `json:"tasks"`
}

func NewTaskListDto(title, description, ownerId string) *TaskListDto {
	if title == "" || ownerId == "" || description == "" {
		return nil
	}

	return &TaskListDto{
		Title:       title,
		Description: description,
		OwnerID:     ownerId,
		MemberIDs:   []string{},
	}
}

func NewTaskListDtoFromGraphql(input model.TasklistInput) *TaskListDto {
	var description string
	if input.Description != nil {
		description = *input.Description
	}
	return &TaskListDto{
		Title:       input.Title,
		Description: description,
		OwnerID:     input.OwnerID,
		MemberIDs:   input.Members,
	}
}
