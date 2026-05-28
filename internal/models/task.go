package models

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

func NewTaskDto(listID, creatorID, title, description string, isCompleted bool) *TaskDto {
	if title == "" {
		return nil
	}

	if listID == "" {
		return nil
	}

	if creatorID == "" {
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
