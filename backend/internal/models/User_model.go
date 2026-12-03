package models
import(
	"errors"
)

type User struct{
	UserID string
	Username string
	Password string
}

var ErrNotFound = errors.New("user not found")