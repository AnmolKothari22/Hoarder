package middlewear

import (
	"net/http"
    "github.com/AnmolKothari22/Hoarder/internal/repository/postgres"
	//"github.com/AnmolKothari22/Hoarder/internal/repository"
	"github.com/gin-gonic/gin"
)



func AuthMiddleware(repo *postgresrepo.SessionRepositoryPostgres) gin.HandlerFunc {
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
        fl ,err :=repo.VerifySessionID(c,[]byte(sessionID))
        if fl{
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