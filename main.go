package main

import (
	"log"

	"github.com/gin-gonic/gin"
	"github.com/rizqyazhar/koda-b10-backend/internal/config"
	"github.com/rizqyazhar/koda-b10-backend/internal/router"
)

func main() {
	srv := gin.Default()

	pool, err := config.DbConnect()
	if err != nil {
		log.Println(err.Error())
		return
	}

	log.Println("Database Connected")
	defer pool.Close()

	router.InitRouter(srv, pool)

	srv.Run("localhost:8000")
}