package models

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
