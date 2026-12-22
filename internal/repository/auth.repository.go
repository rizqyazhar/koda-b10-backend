package repository

import (
	"context"
	"errors"
	"log"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rizqyazhar/koda-b10-backend/internal/model"
)

type AuthRepository struct{
	pool *pgxpool.Pool
}

func NewAuthRepository(pool *pgxpool.Pool) *AuthRepository {
	return &AuthRepository{
		pool: pool,
	}
}

func (ar *AuthRepository) Register(ctx context.Context, fullname, email, hashedPwd string) (pgconn.CommandTag, error) {
	sql := `INSERT INTO users (fullname, email, password)
					VALUES ($1, $2, $3);`

	args := []any{
		fullname, email, hashedPwd,
	}

	return ar.pool.Exec(ctx, sql, args...)
}

func (ar *AuthRepository) Getuser(ctx context.Context, email string) (model.User ,error) {
	sql := `SELECT id, fullname, email, password
					FROM users
					WHERE email = $1;`

	args := []any{email}					

	var user model.User
	if err := ar.pool.QueryRow(ctx, sql, args...).Scan(&user.Id, &user.Fullname, &user.Email, &user.Password); err != nil {
		log.Println(err.Error())
		if errors.Is(err, pgx.ErrNoRows) {
			return model.User{}, err
		}
		return model.User{}, errors.New("Internal server error")
	}
	return user, nil
}