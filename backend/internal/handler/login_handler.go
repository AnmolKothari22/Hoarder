package handler

import (
	//"fmt"
	"net/http"
	//"github.com/AnmolKothari22/Hoarder/internal/models"
	//"github.com/AnmolKothari22/Hoarder/internal/repository"
	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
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

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to process password"})
		return
	}

	UserExist,err:=h.repo.VerifyUsernamePassword(c,string(hashedPassword),input.Username)

	if err!=nil{ // no login
		c.JSON(http.StatusInternalServerError, gin.H{
            "success": false,
            "message": "Internal Error",
        })
        return
	}


	if UserExist{ //login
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
