package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rizqyazhar/koda-b10-backend/internal/model"
)

type UsersRepository struct {
	pool *pgxpool.Pool
}

func NewUsersRepository(pool *pgxpool.Pool) *UsersRepository {
	return &UsersRepository{
		pool: pool,
	}
}

func (ur *UsersRepository) GetUserByID(ctx context.Context, id string) (model.User, error) {
	sql := `
		SELECT id, fullname, email
		FROM users
		WHERE id = $1;
	`

	var user model.User

	err := ur.pool.QueryRow(ctx, sql, id).Scan(
		&user.Id,
		&user.Fullname,
		&user.Email,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return model.User{}, err
		}

		return model.User{}, err
	}

	return user, nil
}