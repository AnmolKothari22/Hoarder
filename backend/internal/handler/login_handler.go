package handler

import (
	//"fmt"
	"fmt"
	"net/http"
	//"github.com/AnmolKothari22/Hoarder/internal/models"
	//"github.com/AnmolKothari22/Hoarder/internal/repository"
	"github.com/gin-gonic/gin"
	//"golang.org/x/crypto/bcrypt"
)

type LoginContent struct {
    Username string `json:"Username" binding:"required"`
    Password string `json:"Password" binding:"required"`
}

func (h *UserHandler)LoginHandler(c *gin.Context){

	//input contract
	var input LoginContent

	// 1. Bind and validate incoming JSON
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	UserExist,err:=h.repo.VerifyUsernamePassword(c,input.Password,input.Username)//whether user with following password and username exist

	if err!=nil{ // no login
		c.JSON(http.StatusInternalServerError, gin.H{
            "success": false,
            "message": "Internal Error",
        })
        return
	}
	fmt.Println(UserExist)

	if UserExist==true{ //login
		SessionID := "test1"

		  // Create cookie
    	c.SetCookie(
        	"SessionID", // Cookie name
        	SessionID,    // Cookie value
        	1800,         // Max age in seconds
        	"/",          // Path
        	"",           // Domain
        	true,         // Secure (HTTPS)
        	true,         // HttpOnly
    	)

		c.JSON(http.StatusOK, gin.H{
        "success": true,
        "message": "Login successful",
    	})


	}else{//no login
		  c.JSON(http.StatusUnauthorized, gin.H{
            "success": false,
            "message": "Invalid credentials",
        })
        return
	}

	

}
