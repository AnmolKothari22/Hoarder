package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"github.com/AnmolKothari22/Hoarder/internal/models"
	"golang.org/x/crypto/bcrypt"
)

type UserRepository interface{
	GetByUsername(ctx context.Context, Username string) (models.User, error)
	GetByUserID(ctx context.Context , UserID string)(models.User, error)
	CreateUser(ctx context.Context, u *models.User)error
}


type PostgressRepository struct{
	db *sql.DB
}

func NewPostgresRepository(db *sql.DB) *PostgressRepository {
    return &PostgressRepository{
        db: db,
    }
}

func (d *PostgressRepository) GetByUserID ( ctx context.Context,ID string)(models.User,error) {
	const q = "Select username from users where userID = $1"
	var u models.User
	err := d.db.QueryRowContext(ctx, q, ID).Scan( &u.UserID)
	if errors.Is(err, sql.ErrNoRows) {
		return models.User{}, models.ErrNotFound
	}
	if err != nil {
		return models.User{}, fmt.Errorf("postgres: get user %s: %w", ID, err)
	}
	return u, nil
}

func (d *PostgressRepository) GetByUsername ( ctx context.Context,username string)(models.User,error) {
	const q = "Select username from users where username = $1"
	var u models.User
	err := d.db.QueryRowContext(ctx, q, username).Scan( &u.Username)
	if errors.Is(err, sql.ErrNoRows) {
		return models.User{}, models.ErrNotFound
	}
	if err != nil {
		return models.User{}, fmt.Errorf("postgres: get user %s: %w", username, err)
	}
	return u, nil
}


func (d *PostgressRepository) CreateUser(ctx context.Context, u *models.User) error {


	if d == nil {
		fmt.Print("nil repo")
        return fmt.Errorf("repository is nil")
    }

    if d.db == nil {
		fmt.Print("database not connected")
        return fmt.Errorf("database connection is nil")
    }

    if u == nil {
		fmt.Print("no user")
        return fmt.Errorf("user is nil")
    }

	const q = `INSERT INTO users (Username,Password) VALUES ($1, $2) RETURNING userid`
	if err :=  d.db.QueryRowContext(ctx, q, u.Username, u.Password).Scan(&u.UserID); err != nil {
		fmt.Println("WHAT THE FUCK ",err)
		return fmt.Errorf("postgres: create user: %w", err)
	}
	
	return nil
}

func (d *PostgressRepository) VerifyUsernamePassword(ctx context.Context , Password string,Username string )(bool,error){
	const q = "Select username , password from users where username = $1"
	var u models.User
	err := d.db.QueryRowContext(ctx, q, Username).Scan( &u.Username,&u.Password)
	if errors.Is(err, sql.ErrNoRows) {
		return false,nil
	}
	if err != nil {
		return false, fmt.Errorf("postgres: get user %s: %w", Username, err)
	}


	//matching pasword by bcrpt compare cause it generate new hash everytime
	err = bcrypt.CompareHashAndPassword(
    	[]byte(u.Password),
    	[]byte(Password),
	)


	if err!=nil{
		fmt.Println("error-----------------",err);
		if errors.Is(err, bcrypt.ErrHashTooShort) {
            return true, nil
        }
		return false,nil
	}
	return true,nil

}
