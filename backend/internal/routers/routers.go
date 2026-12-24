package routers

import (
	"github.com/AnmolKothari22/Hoarder/internal/handler"
	//"github.com/AnmolKothari22/Hoarder/internal/middleware"
	"github.com/gin-gonic/gin"

	//"github.com/AnmolKothari22/Hoarder/internal/repository/postgres"
	//"github.com/AnmolKothari22/Hoarder/internal/middleware"
	"database/sql"

	"github.com/gin-contrib/cors"
)


type Handlers struct {
    LoginHandler  handler.LoginHandler
    SignUpHandler handler.SignUpHandler
    HomeHandler   handler.HomeHandler
    UploadHandler handler.UploadHandler
}

func NewHandler(LoginHandler  *handler.LoginHandler,SignUpHandler *handler.SignUpHandler,HomeHandler *handler.HomeHandler,UploadHandler *handler.UploadHandler) *Handlers {
	
	return &Handlers{
        LoginHandler  : *LoginHandler,
    	SignUpHandler : *SignUpHandler,
    	HomeHandler   : *HomeHandler,
    	UploadHandler : *UploadHandler,
    }
}


type Middlewares struct {
    Auth gin.HandlerFunc
}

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



func SetUpRouter(db *sql.DB,handlers Handlers , middlewares Middlewares) *gin.Engine {

	router := gin.Default()

	// CORS configuration
	configure_CORS(router)

	//public routes 
	//router.GET("/pong",userHandler.PongHandler)
	router.POST("/login",handlers.LoginHandler.Login)
	router.POST("/signup", handlers.SignUpHandler.SignUp)

	//protected routes
	protected:=router.Group("/user")
	protected.Use(middlewares.Auth)
	protected.POST("/Home", handlers.HomeHandler.Home)
	protected.POST("/upload",handlers.UploadHandler.Upload)
	protected.GET("/me",handler.Me) // no abstraction
	return router
}


