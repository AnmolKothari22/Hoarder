package models

import (
	"os"
	"time"
	"github.com/google/uuid"
)

type File struct{
	FileID 		uuid.UUID
	FileName 	string
	UserID 		string
	CreatedAt 	time.Time
	DeletedAt 	time.Time
	file 		os.File
}