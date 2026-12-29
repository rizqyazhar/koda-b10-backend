package router

import (
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rizqyazhar/koda-b10-backend/internal/controller"
	"github.com/rizqyazhar/koda-b10-backend/internal/repository"
	"github.com/rizqyazhar/koda-b10-backend/internal/service"
)

func InitAuthRouter(srv *gin.Engine, pool *pgxpool.Pool) {
	authRepository := repository.NewAuthRepository(pool)
	authService := service.NewAuthService(authRepository)
	authController := controller.NewAuthController(authService)

	auth := srv.Group("auth")
	
	auth.POST("/register", authController.Register)
	auth.POST("/login", authController.Login)
	auth.POST("/logout", authController.Logout)
}