package handlers

type SyncUserRequest struct {
	Email      string   `json:"email"`
	GitHubOrgs []string `json:"github_orgs"`
}

type CreateListRequest struct {
	Name string `json:"name"`
}

type AddMemberRequest struct {
	Email string `json:"email"`
}

type AddTaskRequest struct {
	Title string `json:"title"`
}
