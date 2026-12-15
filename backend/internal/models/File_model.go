package models

import (
	"os"
	"time"
)

type File struct{
	FileID string
	UserID string
	Created_At time.Time
	Deleted_At time.Time
	file os.File
}