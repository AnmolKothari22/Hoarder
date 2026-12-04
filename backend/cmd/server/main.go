package main

import (
	"fmt"
	"log"
	//"os"
	"github.com/joho/godotenv"

	"github.com/AnmolKothari22/Hoarder/internal/database"
	"github.com/AnmolKothari22/Hoarder/internal/routers"
)

func main(){
	err := godotenv.Load()
    if err != nil {
        log.Fatal("Error loading .env:", err)
    }

	//setting up database
	pgdb,err:=database.ConnectPostgres()
	if err!=nil{
		fmt.Print("error occured",err)
	}
	//fmt.Println("Database connected successfully",pgdb.Ping())
	defer pgdb.Close()

	//setting up routers
	router:=routers.SetUpRouter(pgdb)
	router.SetTrustedProxies(nil)
	  // 3. Start server
    if err := router.Run(":8080"); err != nil {
        log.Fatal("Server failed:", err)
    }
	

}


