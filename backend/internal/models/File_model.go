package models

import (
	"os"
	"time"
)

type File struct{
	FileID 		string
	FileName 	string
	UserID 		string
	CreatedAt 	time.Time
	DeletedAt 	time.Time
	file 		os.File
}