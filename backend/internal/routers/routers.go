package routers

import (
	"github.com/gin-gonic/gin"
	"github.com/AnmolKothari22/Hoarder/internal/handler"
)

func SetUpRouter() *gin.Engine {

	router := gin.Default()

	router.GET("/",handler.Pong_Handler)
	
	return router
}


