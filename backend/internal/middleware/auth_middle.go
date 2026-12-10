package middlewear


import(
	"github.com/gin-gonic/gin"
	"net/http"

)

func AuthMiddleware() gin.HandlerFunc {
    return func(c *gin.Context) {
        sessionID, err := c.Cookie("sessionID")

        if err != nil {
            c.JSON(http.StatusUnauthorized, gin.H{
                "success": false,
                "message": "Session cookie missing",
            })
            c.Abort()
            return
        }

        // Check session in database
        if sessionID != "abc123" {
            c.JSON(http.StatusUnauthorized, gin.H{
                "success": false,
                "message": "Invalid or expired session",
            })
            c.Abort()
            return
        }

        c.Set("user_id", "123")

        c.Next()
    }
}