package postgresrepo

import (
	"context"
	"database/sql"
	"github.com/google/uuid"
	"github.com/AnmolKothari22/Hoarder/internal/models"
	//"github.com/google/uuid"
)

type SessionRepositoryPostgres struct{
	db *sql.DB
}

func NewSessionRepositoryPostgres(db *sql.DB) *SessionRepositoryPostgres {
    return &SessionRepositoryPostgres{
        db: db,
    }
}

func (d *SessionRepositoryPostgres) VerifySessionID(ctx context.Context,TokenID []byte )(bool,error){
	const q ="SELECT Count(TokenHash) from sessions where TokenHash = $1"
	c:=0
	err := d.db.QueryRowContext(ctx, q, TokenID).Scan(&c)

	if err != nil {
		return false, models.ErrNotFound
	}

	if c>0 {
		return true , nil
	}
	return false,nil
	
}

func (d *SessionRepositoryPostgres) GetSessionIDsByUserID(ctx context.Context, UserID uuid.UUID) ([]string, error){
	const q ="SELECT tokenhash from sessions where userid = $1"

	rows,err := d.db.QueryContext(ctx,q,UserID)

	rows.Close();
	var array []string
	if err!=nil{
		return array , err
	}

	for rows.Next() {
		var temp string
		_ = rows.Scan(&temp)
		array=append(array, temp)
	}

	return array , nil

}