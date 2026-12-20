package main

import (
	"github.com/gin-gonic/gin"
	"github.com/rizqyazhar/koda-b10-backend/internal/router"
)

func main() {
	srv := gin.Default()

	router.InitRouter(srv)

	srv.Run("localhost:8000")
}