package main

import (
	"fmt"
	"log"

	//"os"
	"github.com/joho/godotenv"

	"github.com/AnmolKothari22/Hoarder/internal/database"
	//"github.com/AnmolKothari22/Hoarder/internal/repository"
	"github.com/AnmolKothari22/Hoarder/internal/service"
	"github.com/AnmolKothari22/Hoarder/internal/handler"
	"github.com/AnmolKothari22/Hoarder/internal/middleware"
	 "github.com/AnmolKothari22/Hoarder/internal/repository/postgres"
	"github.com/AnmolKothari22/Hoarder/internal/routers"
)

func main(){

	//loading env
	err := godotenv.Load()
    if err != nil {
        log.Fatal("Error loading .env:", err)
    }

	//setting up database
	pgdb,err:=database.ConnectPostgres()
	if err!=nil{
		fmt.Print("error occured",err)
	}
	defer pgdb.Close()

	//repos
	userRepo := postgresrepo.NewUserRepositoryPostgres(pgdb);
	sessionRepo := postgresrepo.NewSessionRepositoryPostgres(pgdb);
	fileRepo := postgresrepo.NewFileRepositoryPostgres(pgdb);

	//services
	authService := service.NewAuthService(userRepo,sessionRepo)
	fileService := service.NewFileService(fileRepo)
    userService := service.NewUserService(userRepo)

	//setup middleware


	//setting up handler
	handlers := routers.Handlers{
        LoginHandler:  *handler.NewLoginHandler(authService),
        SignUpHandler: *handler.NewSignupHandler(authService),
        HomeHandler:   *handler.NewHomeHandler(userService,fileService),
        UploadHandler: *handler.NewUploadHandler(fileService),
    }

	//setting up middleware
	authMiddleware := middlewear.AuthMiddleware(sessionRepo,userRepo)
	// Group middleware
	middlewares := routers.Middlewares{
    	Auth: authMiddleware,
	}
	

	//setting up routers
	router:=routers.SetUpRouter(pgdb,handlers,middlewares)
	router.SetTrustedProxies(nil)


	// 3. Start server
    if err := router.Run(":8080"); err != nil {
        log.Fatal("Server failed:", err)
    }
	

}


