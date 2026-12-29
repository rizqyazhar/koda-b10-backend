package main

import (
	"fmt"
	"log"
	"os"
	"runtime"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"github.com/rizqyazhar/koda-b10-backend/internal/config"
	"github.com/rizqyazhar/koda-b10-backend/internal/middleware"
	"github.com/rizqyazhar/koda-b10-backend/internal/router"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Fatal("Error loading .env file")
	}

	srv := gin.Default()

	srv.Use(middleware.CORSMiddleware())

	pool, err := config.DbConnect()
	if err != nil {
		log.Println(err.Error())
		return
	}

	log.Println("Database Connected")
	defer pool.Close()

	router.InitRouter(srv, pool)

	var host string

	if runtime.GOOS == "windows" {
		host = "localhost"
	}

	port, err := strconv.Atoi(os.Getenv("APP_PORT"))
	
	if err != nil {
		log.Fatal("Invalid port, ", port)
	}

	srv.Run(fmt.Sprintf("%s:%d", host, port))
}