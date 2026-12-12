package repository

import (
	"context"
	"github.com/AnmolKothari22/Hoarder/internal/models"
)

func (d *PostgressRepository) VerifySessionID(ctx context.Context,TokenID []byte , Username string)(bool,error){
	const q ="SELECT Count(TokenHash) from sessions where TokenHash = $1"
	c:=0
	err := d.db.QueryRowContext(ctx, q, TokenID , Username).Scan(&c)

	if err != nil {
		return false, models.ErrNotFound
	}

	if c>0 {
		return true , nil
	}
	return false,nil
	
}