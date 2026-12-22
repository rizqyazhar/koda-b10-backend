package controller

import (
	"errors"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/rizqyazhar/koda-b10-backend/internal/apierror"
	"github.com/rizqyazhar/koda-b10-backend/internal/dto"
	"github.com/rizqyazhar/koda-b10-backend/internal/service"
)

type AuthController struct{
	as *service.AuthService
}

func NewAuthController(as *service.AuthService) *AuthController {
	return &AuthController{
		as: as,
	}
}

func (ac *AuthController) Register(c *gin.Context) {
	var registerRes dto.Register

	if err := c.ShouldBindWith(&registerRes, binding.JSON); err != nil {
		c.JSON(http.StatusInternalServerError, dto.Response{
			Msg: err.Error(),
			Success: false,
		})	
		return
	}

	if err := ac.as.CreateNewUser(c,registerRes); err != nil {
		log.Println(err.Error())
		if errors.Is(err, apierror.ErrDuplicate) {
			c.JSON(http.StatusConflict, dto.Response{
				Msg: err.Error(),
			})
			return
		}

		if errors.Is(err, apierror.ErrFailedRegister) {
			c.JSON(http.StatusInternalServerError, dto.Response{
				Msg: err.Error(),
			})
			return
		}
	} 

	c.JSON(http.StatusCreated, dto.Response{
		Msg: "register success",
		Success: true,
	})
}