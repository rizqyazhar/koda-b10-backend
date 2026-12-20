package router

import (
	"github.com/gin-gonic/gin"
)


func InitRouter(srv *gin.Engine) {
	InitLoginRouter(srv)
	InitRegisterRouter(srv)
}


