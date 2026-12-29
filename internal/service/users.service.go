package service

import (
	"context"
	"errors"
	"log"

	"github.com/jackc/pgx/v5"
	"github.com/rizqyazhar/koda-b10-backend/internal/apierror"
	"github.com/rizqyazhar/koda-b10-backend/internal/dto"
	"github.com/rizqyazhar/koda-b10-backend/internal/model"
	"github.com/rizqyazhar/koda-b10-backend/internal/repository"
	"github.com/rizqyazhar/koda-b10-backend/pkg/a2id"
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

func (us *UsersService) UpdateUser(
	ctx context.Context,
	id string,
	updateReq dto.UpdateUser,
) error {

	_, err := us.ur.GetUserByID(ctx, id)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return apierror.ErrUserNotFound
		}

		return apierror.ErrFailedUpdateUser
	}

	if updateReq.Fullname == nil && updateReq.Password == nil {
		return apierror.ErrEmptyUpdate
	}

	var hashedPassword *string

	if updateReq.Password != nil {
		hc := a2id.NewRecommendedHashConfig()

		hash := hc.GenHash(*updateReq.Password)
		hashedPassword = &hash
	}

	err = us.ur.UpdateUser(
		ctx,
		id,
		updateReq.Fullname,
		hashedPassword,
	)

	if err != nil {
		log.Println("Update user error:", err)
		return apierror.ErrFailedUpdateUser
	}

	return nil
}

func (us *UsersService) DeleteUser(
	ctx context.Context,
	id string,
) error {

	_, err := us.ur.GetUserByID(ctx, id)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return apierror.ErrUserNotFound
		}

		return apierror.ErrFailedDeleteUser
	}

	err = us.ur.DeleteUser(ctx, id)
	if err != nil {
		log.Println("Delete user error:", err)
		return apierror.ErrFailedDeleteUser
	}

	return nil
}