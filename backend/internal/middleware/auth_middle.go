package middlewear

import (
	"fmt"
	"net/http"

	"github.com/AnmolKothari22/Hoarder/internal/repository/postgres"
	"github.com/google/uuid"

	//"github.com/AnmolKothari22/Hoarder/internal/repository"
	"github.com/gin-gonic/gin"
)



func AuthMiddleware(sessionRepo *postgresrepo.SessionRepositoryPostgres, userRepo *postgresrepo.UserRepositoryPostgres ) gin.HandlerFunc {
    return func(c *gin.Context) {
        sessionID, err := c.Cookie("SessionID")
        if err != nil {
            fmt.Println("error in middle 1")
            c.JSON(http.StatusUnauthorized, gin.H{
                "success": false,
                "message": "Session cookie missing",
            })
            c.Abort()
            return
        }

        SessionID,err := uuid.Parse(sessionID)
        if err != nil {
             fmt.Println("error in middle 2")
            c.JSON(http.StatusUnauthorized, gin.H{
                "success": false,
                "message": "Session cookie not valid",
            })
            c.Abort()
            return
        }

        // Check session in database
        valid, err := sessionRepo.VerifySessionID(c, SessionID)
        if err != nil || !valid {
             fmt.Println("error in middle 3")
            c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
                "authenticated": false,
            })
            return
        }

        //setting up userid as key value pair for whole request
        user,err:=userRepo.GetUserBySessionID(c,SessionID);
        if err!=nil{
            c.AbortWithError(http.StatusInternalServerError,err)
        }
        c.Set("UserID",user.UserID)
        c.Set("Username",user.Username)
        fmt.Println("global name and id set",user.UserID,user.Username)


        c.Next()
    }
}