package service

import (
	"context"
	"errors"
	"log"

	"github.com/jackc/pgx/v5"
	"github.com/rizqyazhar/koda-b10-backend/internal/apierror"
	"github.com/rizqyazhar/koda-b10-backend/internal/dto"
	"github.com/rizqyazhar/koda-b10-backend/internal/repository"
	"github.com/rizqyazhar/koda-b10-backend/pkg/a2id"
)

type AuthService struct {
	ar *repository.AuthRepository
}

func NewAuthService(ar *repository.AuthRepository) *AuthService {
	return &AuthService{
		ar: ar,
	}
}

func (as *AuthService) CreateNewUser(ctx context.Context, registerRes dto.Register) error {
	user, err := as.ar.Getuser(ctx, registerRes.Email)

	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return err
	}

	if user.Email != "" {
		return apierror.ErrDuplicate
	}

	hc := a2id.NewRecommendedHashConfig()
	hashedPass := hc.GenHash(registerRes.Password)

	cmd, err := as.ar.Register(ctx, registerRes.Fullname, registerRes.Email, hashedPass)

	if err != nil {
		log.Println(err.Error())
		return err
	}

	if cmd.RowsAffected() == 0 {
		return apierror.ErrFailedRegister
	}

	return nil
}