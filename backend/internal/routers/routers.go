package routers

import (
	"github.com/gin-gonic/gin"
	"github.com/AnmolKothari22/Hoarder/internal/handler"
	"github.com/AnmolKothari22/Hoarder/internal/repository/postgres"
	"github.com/AnmolKothari22/Hoarder/internal/middleware"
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
		 AllowCredentials: true,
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

	router.GET("/pong",userHandler.PongHandler)
	router.POST("/upload", userHandler.UploadHandler,middlewear.AuthMiddleware(userRepo))
	router.POST("/login", userHandler.LoginHandler)
	router.POST("/signup", userHandler.SignUpHandler)
	router.POST("/Home", userHandler.HomeHandler)
	return router
}


