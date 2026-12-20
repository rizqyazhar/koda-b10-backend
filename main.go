package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
)

type Users struct {
	Name string `json:"name" validate:"required"`
	Email string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=8,max=16"`
}

var user1 = Users{
	Name: "john", Email: "john@mail.com", Password: "12345678",
}

type Login struct {
	Email string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=8,max=16"`
}

func main() {
	router := gin.Default()

	router.POST("/login", login)

	router.POST("/register", register)

	router.Run("localhost:8000")
}

func register(c *gin.Context) {
	validate := validator.New()
	var req Users

	if err := c.ShouldBindWith(&req, binding.JSON); err != nil {
		c.JSON(http.StatusOK, gin.H{
			"error": err.Error(),
			"status": false,
		})
		return
	}

	if err := validate.Struct(req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
			"status": false,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": req,
		"status": "success",
	})
}

func login(c *gin.Context) {
	validate := validator.New()

	var req Login

	if err := c.ShouldBindWith(&req, binding.JSON); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": err.Error(),
				"status": false,
			})	
			return
	}

	if err := validate.Struct(req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"errors": err.Error(),
			"status": false,
		})
		return
	}

	if req.Email != user1.Email || req.Password != user1.Password {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Wrong email or Password",
			"status": false,
		})
		return
	}

	c.JSON(http.StatusBadRequest, gin.H{
		"data": req,
		"status": "success",
	})
	}