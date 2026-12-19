package handler

import (
	"fmt"
	"net/http"
	"github.com/google/uuid"
	"github.com/gin-gonic/gin"
	"github.com/AnmolKothari22/Hoarder/internal/service"
)

type HomeHandler struct {
    UserService service.UserService
	FileService service.FileService
}

func NewHomeHandler(UserServ *service.UserService,FileServ *service.FileService) *HomeHandler {
    return &HomeHandler{
        UserService: *UserServ,
		FileService: *FileServ,
    }
}


func (h *HomeHandler)Home(c *gin.Context){
	sessionID,err :=c.Cookie("SessionID");

	if err!=nil{
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
	}

	SessionID,err:=uuid.Parse(sessionID)
	if err!=nil{
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
	}

	// get user by session id!!! to be fixed
	username , err := h.UserService.GetUserByID(c,SessionID)

	if err!=nil{
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
	}
	fmt.Print(username)

}