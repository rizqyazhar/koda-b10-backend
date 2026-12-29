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

func (ac *AuthController) Login(c *gin.Context) {
    var loginReq dto.Login

    if err := c.ShouldBindJSON(&loginReq); err != nil {
        c.JSON(http.StatusBadRequest, dto.Response{
            Msg:     err.Error(),
            Success: false,
        })
        return
    }

    user, err := ac.as.Login(
        c.Request.Context(),
        loginReq,
    )

    if err != nil {
        log.Println("Login error:", err)

        if errors.Is(err, apierror.ErrUserNotFound) ||
            errors.Is(err, apierror.ErrWrongPassword) {

            c.JSON(http.StatusUnauthorized, dto.Response{
                Msg:     "email atau password salah",
                Success: false,
            })
            return
        }

        c.JSON(http.StatusInternalServerError, dto.Response{
            Msg:     "internal server error",
            Success: false,
        })
        return
    }

    c.JSON(http.StatusOK, dto.Response{
        Msg:     "Login Success",
        Success: true,
        Data:    user,
    })
}

func (ac *AuthController) Logout(c *gin.Context) {
	c.JSON(http.StatusOK, dto.Response{
		Msg:     "logout success",
		Success: true,
	})
}