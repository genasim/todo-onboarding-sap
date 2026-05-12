package models

type Task struct {
	id          int
	userId      int
	categoryId  int
	title       string
	description string
	isCompleted bool
	priority    string
	dueDate     string
	createdAt   string
	updatedAt   string
}
