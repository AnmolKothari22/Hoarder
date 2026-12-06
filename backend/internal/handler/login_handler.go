package handler

import (
	"fmt"
	"net/http"
	"github.com/AnmolKothari22/Hoarder/internal/models"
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

	

}
