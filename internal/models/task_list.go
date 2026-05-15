package models

import (
	"strings"

	"github.com/google/uuid"
)

type TaskList struct {
	ID           string   `json:"id"`
	Name         string   `json:"name"`
	OwnerEmail   string   `json:"owner_email"`   // The creator (User.Email)
	MemberEmails []string `json:"member_emails"` // List of users allowed to read/modify
}

func NewTaskList(name, ownerEmail string, memberEmails []string) *TaskList {
	if strings.Compare(name, "") == 0 {
		return nil
	}

	if strings.Compare(ownerEmail, "") == 0 {
		return nil
	}

	if memberEmails == nil {
		return nil
	}

	id := uuid.New().String()
	return &TaskList{
		ID:           id,
		Name:         name,
		OwnerEmail:   ownerEmail,
		MemberEmails: memberEmails,
	}
}
