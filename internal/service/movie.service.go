package service

import (
	"context"

	"github.com/rizqyazhar/koda-b10-backend/internal/dto"
	"github.com/rizqyazhar/koda-b10-backend/internal/model"
	"github.com/rizqyazhar/koda-b10-backend/internal/repository"
)

type MovieService struct{
	mr *repository.MovieRepository
}

func NewMovieService(mr *repository.MovieRepository) *MovieService {
	return &MovieService{
		mr: mr,
	}
}

func (ms *MovieService) GetById(ctx context.Context, id int) (model.Movie, error) {
	return ms.mr.GetById(ctx, id)
}

func (ms *MovieService) GetByTitle(ctx context.Context, title string) (model.Movie, error) {
	return ms.mr.GetByTitle(ctx, title)
}

func (ms *MovieService) GetAllByGenre(ctx context.Context, genre string) ([]model.Movie, error) {
	return ms.mr.GetAllByGenre(ctx, genre)
}

func (ms *MovieService) AddNewMovie(ctx context.Context, newMovieRes dto.UpdateMovie) error {
	return ms.mr.AddNewMovie(ctx, newMovieRes)
}

func (ms *MovieService) EditMovie(ctx context.Context, editMovieRes dto.UpdateMovie, id int) error {
	return ms.mr.EditMovie(ctx, editMovieRes, id)
}