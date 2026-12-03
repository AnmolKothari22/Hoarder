package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"github.com/AnmolKothari22/Hoarder/internal/models"
)

type UserRepository interface{
	GetByUsername(ctx context.Context, Username string) (models.User, error)
	GetByUserID(ctx context.Context , UserID string)(models.User, error)
	CreateUser(ctx context.Context, u *models.User)
}


type PostgressRepository struct{
	db *sql.DB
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
	const q = `INSERT INTO users (name, email) VALUES ($1, $2) RETURNING id`
	if err := d.db.QueryRowContext(ctx, q, u.Username, u.Password).Scan(&u.UserID); err != nil {
		return fmt.Errorf("postgres: create user: %s", err)
	}
	return nil
}

