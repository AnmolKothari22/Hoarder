package service


import(
	"net/http"
	"fmt"
	"github.com/gin-gonic/gin"
	"crypto/rand"
	"github.com/AnmolKothari22/Hoarder/internal/repository"
	"github.com/AnmolKothari22/Hoarder/internal/models"
)

func generate_rand_string()string{
	r:=rand.Text()
	return r

}

type AuthService struct {
    userRepo 	repository.UserRepository
	sessionRepo repository.SessionRepository
}

func NewAuthService(userRepo repository.UserRepository,sessionRepo repository.SessionRepository) *AuthService {

    return &AuthService{
		userRepo: userRepo ,
		sessionRepo: sessionRepo,
	}
}


func (a *AuthService) Login(c *gin.Context ,password , username string){

	UserExist,err:=a.userRepo.VerifyUsernamePassword(c,password,username)//whether user with following password and username exist

	if err!=nil{ // no login
		c.JSON(http.StatusInternalServerError, gin.H{
            "success": false,
            "message": "Internal Error",
        })
        return
	}
	fmt.Println(UserExist)

	if UserExist==true{ //login

		//extracting userid from username
		User,_:=a.userRepo.GetByUsername(c,username)
		userId:=User.UserID
		fmt.Println(userId)

		//generating random session id
		SessionID := generate_rand_string()
		SessionID_bytes := []byte(SessionID)

		//setting new session
		a.sessionRepo.SetNewSession(c,userId,SessionID_bytes)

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


func (a *AuthService)SignUp(c *gin.Context ,hashedPassword , Username string){

	u := models.User{ //creating user
	Password: hashedPassword,
	Username: Username,
	}

	err := a.userRepo.CreateUser(c,&u) // creating user using postgress
	if(err!=nil){
		fmt.Println("ERROR==================",err)
		print("+++++++error----------------",&err)
		c.Status((http.StatusNoContent))
		return
	}
	c.Status(http.StatusOK)

}


