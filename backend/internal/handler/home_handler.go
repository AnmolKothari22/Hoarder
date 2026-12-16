package handler

import (
	"fmt"
	"net/http"
	"github.com/google/uuid"
	"github.com/gin-gonic/gin"
)



func (h *UserHandler)HomeHandler(c *gin.Context){
	sessionID,err :=c.Cookie("SessionID");

	if err!=nil{
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
	}

	SessionID,err:=uuid.Parse(sessionID)
	if err!=nil{
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
	}

	username,err:=h.repo.GetByUserID(c,SessionID)
	if err!=nil{
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
	}

	fmt.Println(username)




}