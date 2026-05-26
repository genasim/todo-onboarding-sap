package repository

import "context"

type Repository[Dto any, T any] interface {
	Create(ctx context.Context, dto Dto) (entity *T, err error)
	FetchByID(ctx context.Context, id string) (entity *T, err error)
	Update(ctx context.Context, entity *T) error
	Delete(ctx context.Context, id string) (deleted string, err error)
	FetchAll(ctx context.Context) ([]T, error)
}
