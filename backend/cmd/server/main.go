package main

import (
	//"github.com/gin-gonic/gin"
	"fmt"

	"github.com/AnmolKothari22/Hoarder/internal/database"
	"github.com/AnmolKothari22/Hoarder/internal/routers"
)

func main(){


	//setting up routers
	router:=routers.SetUpRouter()
	router.SetTrustedProxies(nil)
	router.Run(":8080")


	//setting up database
	pgdb,err:=database.ConnectPostgres()
	if err!=nil{
		fmt.Print()
	}
	defer pgdb.Close()
	

}


