package routers

import (
	"github.com/gin-gonic/gin"
	"github.com/AnmolKothari22/Hoarder/internal/handler"
	"github.com/AnmolKothari22/Hoarder/internal/repository"
	"github.com/gin-contrib/cors"
	"database/sql"
)

func configure_CORS(router *gin.Engine){
	router.Use(cors.New(cors.Config{
        AllowOrigins: []string{
            "http://localhost:5173",
        },
        AllowMethods: []string{
            "GET", "POST", "PUT", "DELETE", "OPTIONS",
        },
        AllowHeaders: []string{
            "Origin",
            "Content-Type",
            "Authorization",
        },
    }))
}



func SetUpRouter(db *sql.DB) *gin.Engine {

	router := gin.Default()

	// CORS configuration
	configure_CORS(router)

	 // Initialize repository
    userRepo := repository.NewPostgresRepository(db)

    // Initialize handler
    userHandler := handler.NewUserHandler(userRepo)

	router.GET("/pong",handler.PongHandler)
	router.POST("/upload", handler.UploadHandler)
	router.POST("/login", handler.LoginHandler)
	router.POST("/signup", userHandler.SignUpHandler)
	return router
}


