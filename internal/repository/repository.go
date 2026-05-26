package repository

type Repository[T any] interface {
	Create(entity *T) error
	GetByID(id string) (*T, error)
	Update(entity *T) error
	Delete(id string) error
	ListAll() ([]*T, error)
}
