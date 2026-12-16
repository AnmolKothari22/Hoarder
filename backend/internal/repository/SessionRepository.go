package repository

import (
	"context"
	//"github.com/AnmolKothari22/Hoarder/internal/models"
	"github.com/google/uuid"
)

type SessionRepository interface{
	GetSessionIDsByUserID(ctx context.Context, UserID uuid.UUID) ([]string, error)
	VerifySessionID(ctx context.Context,TokenID []byte,Username string)(bool,error)
}

