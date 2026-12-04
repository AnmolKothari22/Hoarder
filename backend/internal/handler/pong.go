package handler
import (
	"net/http"
	"github.com/gin-gonic/gin"
)

func (h *UserHandler)PongHandler(c *gin.Context){
	c.JSON(http.StatusOK, gin.H{"user": "ponger scout", "status": "no value"})
}