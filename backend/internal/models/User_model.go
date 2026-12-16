package models
import(
	"errors"
	"github.com/google/uuid"
)

type User struct{
	UserID uuid.UUID
	Username string
	Password string
}

var ErrNotFound = errors.New("user not found")