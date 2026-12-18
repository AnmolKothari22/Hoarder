package service

import (
	"github.com/AnmolKothari22/Hoarder/internal/repository"
    "github.com/AnmolKothari22/Hoarder/internal/models"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type UserService struct {
    userRepo repository.UserRepository
}

func NewUserService(userRepo repository.UserRepository,) *UserService {

    return &UserService{
		userRepo: userRepo,
    }
}

func (u *UserService) GetUserByID(c *gin.Context,ID uuid.UUID)(models.User,error){

    user ,err:=u.userRepo.GetByUserID(c,ID)
    if err!=nil{
        return models.User{},err
    }
    return user , nil
    
}