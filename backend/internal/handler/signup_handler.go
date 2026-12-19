package handler

import (
	"net/http"
	"github.com/AnmolKothari22/Hoarder/internal/service"
	//"github.com/AnmolKothari22/Hoarder/internal/repository"
	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

type SignUpHandler struct {
    AuthService service.AuthService
}

func NewSignupHandler(AuthServ *service.AuthService) *SignUpHandler {
    return &SignUpHandler{
        AuthService: *AuthServ,
    }
}

type SignupContent struct {
    Username string `json:"Username" binding:"required"`
    Password string `json:"Password" binding:"required"`
}


func (h *SignUpHandler)SignUp(c *gin.Context){
	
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

	h.AuthService.SignUp(c,string(hashedPassword),string(input.Username));
	
}
