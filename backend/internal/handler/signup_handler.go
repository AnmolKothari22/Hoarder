package handler

import (
	"fmt"
	"net/http"

	"github.com/AnmolKothari22/Hoarder/internal/models"
	//"github.com/AnmolKothari22/Hoarder/internal/repository"
	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

type SignupContent struct {
    Username string `json:"Username" binding:"required"`
    Password string `json:"Password" binding:"required"`
}


func (h *UserHandler)SignUpHandler(c *gin.Context){
	
	//input contract
	var input SignupContent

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


	u := models.User{ //creating user
	Password: string(hashedPassword),
	Username: input.Username,
	}
	print(string(hashedPassword),input.Username)

	err=h.repo.CreateUser(c,&u) // creating user using postgress
	if(err!=nil){
		fmt.Println("ERROR==================",err)
		print("+++++++error----------------",&err)
		c.Status((http.StatusNoContent))
		return
	}
	c.Status(http.StatusOK)
	
}
