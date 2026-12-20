package controller

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
	"github.com/rizqyazhar/koda-b10-backend/internal/dto"
)

var user1 = dto.Users{
	Name: "john", Email: "john@mail.com", Password: "12345678",
}

func LoginController(c *gin.Context) {
	validate := validator.New()

	var req dto.Login

	if err := c.ShouldBindWith(&req, binding.JSON); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":  err.Error(),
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
			"error":  "Wrong email or Password",
			"status": false,
		})
		return
	}

	c.JSON(http.StatusBadRequest, gin.H{
		"data":   req,
		"status": "success",
	})
}