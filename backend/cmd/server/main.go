package main

import (
	//"github.com/gin-gonic/gin"
	"github.com/AnmolKothari22/Hoarder/internal/routers"
)

func main(){
	
	router:=routers.SetUpRouter()
	router.SetTrustedProxies(nil)
	router.Run(":8080")
}


