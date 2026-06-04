package handlers

type CreateListRequest struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	OwnerID     string `json:"owner_id"`
}

type CreateTaskRequest struct {
	Title       string `json:"title"`
	CreatorID   string `json:"creator_id"`
	Description string `json:"description"`
}

type AddMemberRequest struct {
	UserId string `json:"user_id"`
}

type AddTaskRequest struct {
	Title string `json:"title"`
}
