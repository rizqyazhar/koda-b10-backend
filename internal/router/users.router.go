package router

import (
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rizqyazhar/koda-b10-backend/internal/controller"
	"github.com/rizqyazhar/koda-b10-backend/internal/middleware"
	"github.com/rizqyazhar/koda-b10-backend/internal/repository"
	"github.com/rizqyazhar/koda-b10-backend/internal/service"
)

func InitUsersRouter(srv *gin.Engine, pool *pgxpool.Pool) {
	usersRepository := repository.NewUsersRepository(pool)
	usersService := service.NewUsersService(usersRepository)
	usersController := controller.NewUsersController(usersService)

	protected := srv.Group("/")
	protected.Use(middleware.AuthMiddleware())

	protected.GET("/users/:id", usersController.ReadUser)
	protected.PATCH("/users/:id", usersController.UpdateUser)
	protected.DELETE("/users/:id", usersController.DeleteUser)
}