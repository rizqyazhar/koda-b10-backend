package service

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/rizqyazhar/koda-b10-backend/internal/apierror"
	"github.com/rizqyazhar/koda-b10-backend/internal/model"
	"github.com/rizqyazhar/koda-b10-backend/internal/repository"
)

type UsersService struct {
	ur *repository.UsersRepository
}

func NewUsersService(ur *repository.UsersRepository) *UsersService {
	return &UsersService{
		ur: ur,
	}
}

func (us *UsersService) ReadUser(ctx context.Context, id string) (model.User, error) {
	user, err := us.ur.GetUserByID(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return model.User{}, apierror.ErrUserNotFound
		}

		return model.User{}, apierror.ErrFailedReadUser
	}

	return user, nil
}