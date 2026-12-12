package repository

import (
	"context"
	//"github.com/AnmolKothari22/Hoarder/internal/models"
)

type SessionRepository interface{
	GetSessionIDsByUserID(ctx context.Context, UserID string) ([]string, error)
	VerifySessionID(ctx context.Context,TokenID []byte,Username string)(bool,error)
}

