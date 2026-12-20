package controller

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
	"github.com/rizqyazhar/koda-b10-backend/internal/dto"
)

func RegisterController(c *gin.Context) {
	validate := validator.New()
	var req dto.Users

	if err := c.ShouldBindWith(&req, binding.JSON); err != nil {
		c.JSON(http.StatusOK, gin.H{
			"error":  err.Error(),
			"status": false,
		})
		return
	}

	if err := validate.Struct(req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":  err.Error(),
			"status": false,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":   req,
		"status": "success",
	})
}