package models

import (
	"strings"
)

type TaskListDto struct {
	Name         string   `json:"name"`
	OwnerEmail   string   `json:"owner_email"`   // The creator (User.Email)
	MemberEmails []string `json:"member_emails"` // List of users allowed to read/modify
}

type TaskList struct {
	TaskListDto
	ID string `json:"id"`
}

func NewTaskListDto(name, ownerEmail string, memberEmails []string) *TaskListDto {
	if strings.Compare(name, "") == 0 {
		return nil
	}

	if strings.Compare(ownerEmail, "") == 0 {
		return nil
	}

	if memberEmails == nil {
		return nil
	}

	return &TaskListDto{
		Name:         name,
		OwnerEmail:   ownerEmail,
		MemberEmails: memberEmails,
	}
}
