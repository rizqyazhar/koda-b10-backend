package controller

import (
	"log"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/rizqyazhar/koda-b10-backend/internal/dto"
	"github.com/rizqyazhar/koda-b10-backend/internal/service"
)

type MovieController struct {
	ms *service.MovieService
}

func NewMovieController(ms *service.MovieService) *MovieController {
	return &MovieController{
		ms: ms,
	}
}

func (mc *MovieController) GetById(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		log.Println(err.Error())
	}

	movie, err := mc.ms.GetById(c.Request.Context(), id)

	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.Response{
			Msg: err.Error(),
			Success: false,
		})
		return
	}

	c.JSON(http.StatusOK, dto.Response{
		Msg: "ok",
		Success: true,
		Data: movie,
	})
}

func (mc *MovieController) GetBySearch(c *gin.Context) {
	t := c.Query("title")
	g := c.Query("genre")
	
	if g != "" {
		mc.GetAllByGenre(c, g)
		return
	}

	if t != "" {
		mc.GetByTitle(c, t)
	}
}

func (mc *MovieController) GetByTitle(c *gin.Context, t string) {
	movie, err := mc.ms.GetByTitle(c.Request.Context(), t)
	
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.Response{
			Msg: err.Error(),
			Success: false,
		})
		return
	}

	c.JSON(http.StatusOK, dto.Response{
		Msg: "ok",
		Success: true,
		Data: movie,
	})
}

func (mc *MovieController) GetAllByGenre(c *gin.Context ,g string) {
	movies, err := mc.ms.GetAllByGenre(c.Request.Context(), g)

	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.Response{
			Msg: err.Error(),
			Success: false,
		})
		return
	}

	c.JSON(http.StatusOK, dto.Response{
		Msg: "ok",
		Success: true,
		Data: movies,
	})
}

func (mc *MovieController) AddNewMovie(c *gin.Context) {
	var newMovieRes dto.UpdateMovie

	permissionHeader := c.GetHeader("x-permission")

	if permissionHeader != "manage" {
		c.JSON(http.StatusBadRequest, dto.Response{
			Msg: "Header invalid",
			Success: false,
		})
		return
	}

	if err := c.ShouldBindWith(&newMovieRes, binding.JSON); err != nil {
		log.Println(err.Error())
		c.JSON(http.StatusOK, dto.Response{
			Msg: "Internal server error",
			Success: false,
		})
		return
	}

	err := mc.ms.AddNewMovie(c, newMovieRes)

	if err != nil {
		c.JSON(http.StatusOK, dto.Response{
			Msg: err.Error(),
			Success: false,
		})
	}

	c.JSON(http.StatusOK, dto.Response{
		Msg: "ok",
		Success: true,
		Data: newMovieRes,
	})
}

func (mc *MovieController) EditMovie(c *gin.Context) {
	id, errConv := strconv.Atoi(c.Param("id"))

	if errConv != nil {
		log.Println(errConv.Error())
		return
	} 
	
	var editMovieRes dto.UpdateMovie

	permissionHeader := c.GetHeader("x-permission")

	if permissionHeader != "manage" {
		c.JSON(http.StatusBadRequest, dto.Response{
			Msg: "Header invalid",
			Success: false,
		})
		return
	}

	if err := c.ShouldBindWith(&editMovieRes, binding.JSON); err != nil {
		log.Println(err.Error())
		c.JSON(http.StatusOK, dto.Response{
			Msg: "Internal server error",
			Success: false,
		})
		return
	}

	err := mc.ms.EditMovie(c, editMovieRes, id)

	if err != nil {
		c.JSON(http.StatusOK, dto.Response{
			Msg: err.Error(),
			Success: false,
		})
		return
	}

	c.JSON(http.StatusOK, dto.Response{
		Msg: "ok",
		Success: true,
		Data: editMovieRes,
	})
}