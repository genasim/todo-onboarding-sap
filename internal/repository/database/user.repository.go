package database

import (
	"context"
	"errors"
	"fmt"
	"todo-sap-onboarding/internal/models"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type UserRepository struct {
	pool *pgxpool.Pool
}

func NewUserRepo(pool *pgxpool.Pool) *UserRepository {
	return &UserRepository{pool: pool}
}

func (repo *UserRepository) Create(ctx context.Context, dto models.UserDto) (*models.User, error) {
	const query = `
		INSERT INTO users (name, email)
		VALUES ($1, $2)
		RETURNING id;
	`

	var id string
	err := repo.pool.QueryRow(ctx, query, dto.Name, dto.Email).Scan(&id)
	if err != nil {
		return nil, fmt.Errorf("failed to insert user: %w", err)
	}

	return &models.User{
		Email: dto.Email,
		Name:  dto.Name,
		ID:    id,
	}, nil
}

func (repo *UserRepository) FetchByID(ctx context.Context, id string) (*models.User, error) {
	const query = "SELECT id, name, email FROM users WHERE id = $1;"
	return repo.fetchUserBy(ctx, query, id)
}

func (repo *UserRepository) FetchUserByEmail(ctx context.Context, email string) (*models.User, error) {
	const query = "SELECT id, name, email FROM users WHERE email = $1;"
	return repo.fetchUserBy(ctx, query, email)
}

func (repo *UserRepository) Update(ctx context.Context, entity *models.User) error {
	const query = "UPDATE users SET name = $1, email = $2 WHERE id = $3;"
	_, err := repo.pool.Exec(ctx, query, entity.Name, entity.Email, entity.ID)
	return err
}

func (repo *UserRepository) Delete(ctx context.Context, userId string) (deleted string, err error) {
	const query = "DELETE FROM users WHERE id = $1;"
	_, err = repo.pool.Exec(ctx, query, userId)
	return userId, err
}

func (repo *UserRepository) FetchByIDsBulk(ctx context.Context, ids []string) ([]*models.User, error) {
	const query = "SELECT id, name, email FROM users WHERE id = ANY($1);"
	return repo.fetchAll(ctx, query, ids)
}

func (repo *UserRepository) FetchAll(ctx context.Context) ([]*models.User, error) {
	const query = "SELECT id, name, email FROM users;"
	return repo.fetchAll(ctx, query)
}

func (repo *UserRepository) fetchAll(ctx context.Context, query string, args ...any) ([]*models.User, error) {
	rows, err := repo.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("could not fetch all users: %w", err)
	}
	defer rows.Close()

	users := []*models.User{}
	for rows.Next() {
		var user models.User
		if err := rows.Scan(&user.ID, &user.Name, &user.Email); err == nil {
			users = append(users, &user)
		}
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}
	return users, nil
}

func (repo *UserRepository) fetchUserBy(ctx context.Context, query string, arg any) (*models.User, error) {
	var user models.User
	err := repo.pool.QueryRow(ctx, query, arg).Scan(&user.ID, &user.Name, &user.Email)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("could not find users based on single criteria %s: %w", arg, err)
		}
		return nil, fmt.Errorf("failed to fetch user: %w", err)
	}
	return &user, nil
}
