package handler
import (
	"net/http"
	"github.com/gin-gonic/gin"
)

func Pong_Handler(c *gin.Context){
	c.JSON(http.StatusOK, gin.H{"user": "ponger scout", "status": "no value"})
}