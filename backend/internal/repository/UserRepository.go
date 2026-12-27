package repository

import (
	"context"
	"github.com/AnmolKothari22/Hoarder/internal/models"
	"github.com/google/uuid"
)

type UserRepository interface{
	GetByUsername(ctx context.Context, Username string) (models.User, error)
	GetByUserID(ctx context.Context , UserID uuid.UUID)(models.User, error)
	GetUserBySessionID( ctx context.Context , SessionID uuid.UUID)(models.User,error)
	CreateUser(ctx context.Context, u *models.User)error
	VerifyUsernamePassword(ctx context.Context , Password string,Username string )(bool,error)
}

