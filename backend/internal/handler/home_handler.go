package handler

import (
	"fmt"
	"net/http"

	"github.com/google/uuid"
	"github.com/AnmolKothari22/Hoarder/internal/service"
	"github.com/gin-gonic/gin"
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
	fmt.Println("request received from sessionid at homehandler:",sessionID)
	if err!=nil{
		//fmt.Println("stage1")
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
	}
	//sessionid from string to uuid
	SessionID,err:=uuid.Parse(sessionID)

	if err!=nil{
		//fmt.Println("stage2")
		c.AbortWithError(http.StatusUnauthorized,err)
	}

	// get user by session id!!!
	user , err := h.UserService.GetUserBySessionID(c,SessionID)
	if err!=nil{
		//fmt.Println("stage3")
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
	}

	// get filenames for particular users
	filenames , err := h.FileService.GetFilenameByUserID(c,user.UserID)

	if err!=nil{
		fmt.Println("stage4")
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
	}
	fmt.Println("data to go :=== ",user,filenames)

	c.JSON(http.StatusOK,gin.H{"user":user.Username,"filenames":filenames})
	
}