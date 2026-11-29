package routers

import (
	"github.com/gin-gonic/gin"
	"github.com/AnmolKothari22/Hoarder/internal/handler"
)

func SetUpRouter() *gin.Engine {

	router := gin.Default()

	router.GET("/pong",handler.Pong_Handler)
	router.POST("/upload", handler.UploadHandler)
	return router
}


