package handler

import (
	"net/http"
	//"github.com/AnmolKothari22/Hoarder/internal/models"
	//"github.com/AnmolKothari22/Hoarder/internal/repository"
	"github.com/gin-gonic/gin"
	"github.com/AnmolKothari22/Hoarder/internal/service"
	//"golang.org/x/crypto/bcrypt"
)

type LoginHandler struct {
    AuthService service.AuthService
}

func NewLoginHandler(AuthServ *service.AuthService) *LoginHandler {
    return &LoginHandler{
        AuthService: *AuthServ,
    }
}



type LoginContent struct {
    Username string `json:"Username" binding:"required"`
    Password string `json:"Password" binding:"required"`
}

func (h *LoginHandler)Login(c *gin.Context){

	//input contract
	var input LoginContent

	// 1. Bind and validate incoming JSON
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	password:=input.Password
	username:=input.Username
	h.AuthService.Login(c,password,username)
}
