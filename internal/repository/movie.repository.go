package repository

import (
	"context"
	"errors"
	"log"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rizqyazhar/koda-b10-backend/internal/dto"
	"github.com/rizqyazhar/koda-b10-backend/internal/model"
)

type MovieRepository struct{
	pool *pgxpool.Pool
}

func NewMovieRepository(pool *pgxpool.Pool) *MovieRepository {
	return &MovieRepository{
		pool: pool,
	}
}

func (mr *MovieRepository) GetById(ctx context.Context, id int) (model.Movie, error) {
	var movie model.Movie
	sql := "SELECT m.id, m.title, m.release_date, m.rating, g.name AS genre, CONCAT(d.first_name, ' ',d.last_name) AS director FROM movies m JOIN genres g ON m.genre_id = g.id JOIN directors d ON m.director_id = d.id WHERE m.id=$1"
	args := []any{id}
	row := mr.pool.QueryRow(ctx, sql, args...)

	if err := row.Scan(&movie.Id, &movie.Title, &movie.Release_date, &movie.Rating, &movie.Genre, &movie.Director); err != nil {
		log.Println(err.Error())
		return model.Movie{}, errors.New("Internal server error")
	}

	return movie, nil
}

func (mr *MovieRepository) GetByTitle(ctx context.Context, title string) (model.Movie, error) {
	var movie model.Movie
	sql := "SELECT m.id, m.title, m.release_date, m.rating, g.name AS genre, CONCAT(d.first_name, ' ',d.last_name) AS director FROM movies m JOIN genres g ON m.genre_id = g.id JOIN directors d ON m.director_id = d.id WHERE m.title=$1"

	args := []any{title}
	row := mr.pool.QueryRow(ctx, sql, args...)

	if err := row.Scan(&movie.Id, &movie.Title, &movie.Release_date, &movie.Rating, &movie.Genre, &movie.Director); err != nil {
		log.Println(err.Error())
		return model.Movie{}, errors.New("Internal server error")
	}

	return movie, nil
}

func (mr *MovieRepository) GetAllByGenre(ctx context.Context, genre string) ([]model.Movie, error) {
	var movies []model.Movie

	sql := "SELECT m.id, m.title, m.release_date, m.rating, g.name AS genre, CONCAT(d.first_name, ' ',d.last_name) AS director FROM movies m JOIN genres g ON m.genre_id = g.id JOIN directors d ON m.director_id = d.id WHERE g.name=$1"

	args := []any{genre}
	rows, err := mr.pool.Query(ctx, sql, args...)

	if err != nil {
		log.Println(err.Error())
		return []model.Movie{}, errors.New("Internal server error")
	}

	for rows.Next() {
		var movie model.Movie
		if err := rows.Scan(&movie.Id, &movie.Title, &movie.Release_date, &movie.Rating, &movie.Genre, &movie.Director); err != nil {
			log.Println(err.Error())
			return []model.Movie{}, errors.New("Internal server error")
		}
		movies = append(movies, movie)
	}
	return movies, nil
}

func (mr *MovieRepository) AddNewMovie(ctx context.Context, newMovieRes dto.UpdateMovie) error {
	sql := "INSERT INTO movies (title, release_date, rating, director_id, genre_id) VALUES ($1, $2, $3, $4, $5)"

	args := []any{newMovieRes.Title, newMovieRes.Release_date, newMovieRes.Rating, newMovieRes.Director_id, newMovieRes.Genre_id}

	_, err := mr.pool.Exec(ctx, sql, args...)
	
	if err != nil {
		log.Println(err.Error())
		return errors.New("Internal server error")
	}

	return nil
}

func (mr *MovieRepository) EditMovie(ctx context.Context, editMovieRes dto.UpdateMovie, id int) error {
	sql := "UPDATE movies SET title = $1, release_date = $2, rating = $3, genre_id = $4, director_id = $5 WHERE id = $6;"

	args := []any{editMovieRes.Title, editMovieRes.Release_date, editMovieRes.Rating, editMovieRes.Director_id, editMovieRes.Genre_id, id}

	_, err := mr.pool.Exec(ctx, sql, args...)
	
	if err != nil {
		log.Println(err.Error())
		return errors.New("Internal server error")
	}

	return nil
}