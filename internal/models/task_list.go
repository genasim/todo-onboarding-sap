package models

type TaskListDto struct {
	Name    string `json:"name"`
	OwnerID string `json:"owner_email"`
	Members []User `json:"members"`
}

type TaskList struct {
	TaskListDto
	ID string `json:"id"`
}

func NewTaskListDto(name, ownerId string, members []User) *TaskListDto {
	if name == "" {
		return nil
	}

	if ownerId == "" {
		return nil
	}

	if members == nil {
		return nil
	}

	return &TaskListDto{
		Name:    name,
		OwnerID: ownerId,
		Members: members,
	}
}
