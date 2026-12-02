package routers

import (
	"github.com/gin-gonic/gin"
	"github.com/AnmolKothari22/Hoarder/internal/handler"
)

func SetUpRouter() *gin.Engine {

	router := gin.Default()

	router.GET("/pong",handler.PongHandler)
	router.POST("/upload", handler.UploadHandler)
	router.POST("/login", handler.LoginHandler)
	router.POST("/signup", handler.SignUpHandler)
	return router
}


