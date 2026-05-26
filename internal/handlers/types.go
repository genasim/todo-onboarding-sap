package handlers

type CreateListRequest struct {
	Title       string `json:"title"`
	Description string `json:"description"`
}

type AddMemberRequest struct {
	Email string `json:"email"`
}

type AddTaskRequest struct {
	Title string `json:"title"`
}
