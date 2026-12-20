package router

import (
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rizqyazhar/koda-b10-backend/internal/controller"
	"github.com/rizqyazhar/koda-b10-backend/internal/repository"
	"github.com/rizqyazhar/koda-b10-backend/internal/service"
)

func InitMovieRouter(srv *gin.Engine, pool *pgxpool.Pool) {
	movieRouter := srv.Group("movie")

	movieRepository := repository.NewMovieRepository(pool)
	movieService := service.NewMovieService(movieRepository)
	MovieController := controller.NewMovieController(movieService)

	movieRouter.GET("/:id", MovieController.GetById)
	movieRouter.GET("/search", MovieController.GetByTitle)
}