package controller

import (
	"errors"
	"net/http"
	"uuid"

	"github.com/gin-gonic/gin"
	"github.com/rizqyazhar/koda-b10-backend/internal/apierror"
	"github.com/rizqyazhar/koda-b10-backend/internal/dto"
	"github.com/rizqyazhar/koda-b10-backend/internal/service"
)

type UsersController struct {
	us *service.UsersService
}

func NewUsersController(us *service.UsersService) *UsersController {
	return &UsersController{
		us: us,
	}
}

func (uc *UsersController) ReadUser(c *gin.Context) {
	id := c.Param("id")

  if _, err := uuid.Parse(id); err != nil {
    c.JSON(http.StatusBadRequest, dto.Response{
        Msg:     "invalid user id",
        Success: false,
    })
    return
  }

	user, err := uc.us.ReadUser(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, apierror.ErrUserNotFound) {
			c.JSON(http.StatusNotFound, dto.Response{
				Msg:     "user not found",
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
		Msg:     "get user success",
		Success: true,
		Data:    dto.UserInfo{
        ID:       user.Id,
        Fullname: user.Fullname,
        Email:    user.Email,
    },
	})
}

func (uc *UsersController) UpdateUser(c *gin.Context) {
	id := c.Param("id")

  if _, err := uuid.Parse(id); err != nil {
    c.JSON(http.StatusBadRequest, dto.Response{
        Msg:     "invalid user id",
        Success: false,
    })
    return
  }

	var updateReq dto.UpdateUser

	if err := c.ShouldBindJSON(&updateReq); err != nil {
		c.JSON(http.StatusBadRequest, dto.Response{
			Msg:     err.Error(),
			Success: false,
		})
		return
	}

	err := uc.us.UpdateUser(c.Request.Context(), id, updateReq)
	if err != nil {
		switch {
		case errors.Is(err, apierror.ErrUserNotFound):
			c.JSON(http.StatusNotFound, dto.Response{
				Msg:     "user not found",
				Success: false,
			})

		case errors.Is(err, apierror.ErrEmptyUpdate):
			c.JSON(http.StatusBadRequest, dto.Response{
				Msg:     err.Error(),
				Success: false,
			})

		default:
			c.JSON(http.StatusInternalServerError, dto.Response{
				Msg:     "failed to update user",
				Success: false,
			})
		}

		return
	}

	c.JSON(http.StatusOK, dto.Response{
		Msg:     "update user success",
		Success: true,
	})
}

func (uc *UsersController) DeleteUser(c *gin.Context) {
	id := c.Param("id")

	if _, err := uuid.Parse(id); err != nil {
		c.JSON(http.StatusBadRequest, dto.Response{
			Msg:     "invalid user id",
			Success: false,
		})
		return
	}

	err := uc.us.DeleteUser(c.Request.Context(), id)

	if err != nil {
		switch {
		case errors.Is(err, apierror.ErrUserNotFound):
			c.JSON(http.StatusNotFound, dto.Response{
				Msg:     "user not found",
				Success: false,
			})

		default:
			c.JSON(http.StatusInternalServerError, dto.Response{
				Msg:     "failed to delete user",
				Success: false,
			})
		}

		return
	}

	c.JSON(http.StatusOK, dto.Response{
		Msg:     "account deleted successfully",
		Success: true,
	})
}