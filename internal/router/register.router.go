package router

import (
	"github.com/gin-gonic/gin"
	"github.com/rizqyazhar/koda-b10-backend/internal/controller"
)

func InitRegisterRouter(srv *gin.Engine) {
	srv.POST("/register", controller.RegisterController)
}
