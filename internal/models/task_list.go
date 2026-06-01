package models

import (
	"todo-sap-onboarding/internal/graph/model"

	"github.com/samber/lo"
)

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
		Members: lo.Map(tasklist.Members, func(member User, _ int) *model.User {
			return new(UserToGraphql(member))
		}),
		Tasks: lo.Map(tasklist.Tasks, func(task Task, _ int) *model.Task {
			return new(TaskToGraphql(task))
		}),
	}
}
