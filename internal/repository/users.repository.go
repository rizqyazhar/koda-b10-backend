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

	args := []any{id}

	var user model.User

	err := ur.pool.QueryRow(ctx, sql, args...).Scan(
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

func (ur *UsersRepository) UpdateUser(
	ctx context.Context,
	id string,
	fullname *string,
	hashedPassword *string,
) error {

	sql := `
		UPDATE users
		SET
			fullname = COALESCE($1, fullname),
			password = COALESCE($2, password)
		WHERE id = $3;
	`

	cmd, err := ur.pool.Exec(
		ctx,
		sql,
		fullname,
		hashedPassword,
		id,
	)

	if err != nil {
		return err
	}

	if cmd.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}

	return nil
}

func (ur *UsersRepository) DeleteUser(
	ctx context.Context,
	id string,
) error {

	sql := `DELETE FROM users WHERE id = $1`

	cmd, err := ur.pool.Exec(ctx, sql, id)
	if err != nil {
		return err
	}

	if cmd.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}

	return nil
}