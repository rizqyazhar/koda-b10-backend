package router

import (
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rizqyazhar/koda-b10-backend/internal/controller"
	"github.com/rizqyazhar/koda-b10-backend/internal/repository"
	"github.com/rizqyazhar/koda-b10-backend/internal/service"
)

func InitMovieRouter(srv *gin.Engine, pool *pgxpool.Pool) {
	movieRepository := repository.NewMovieRepository(pool)
	movieService := service.NewMovieService(movieRepository)
	MovieController := controller.NewMovieController(movieService)
	
	api := srv.Group("api")
	{
		movies := api.Group("/movies")
		movies.GET("/:id", MovieController.GetById)
		movies.GET("/search", MovieController.GetBySearch)

		movies.POST("/", MovieController.AddNewMovie)

		movies.PATCH("/edit/:id", MovieController.EditMovie)
	}
}