package postgresrepo
import (
	"fmt"
	"context"
	"database/sql"
	"github.com/google/uuid"
)


type FileRepositoryPostgres struct{
	db *sql.DB
}

func NewFileRepositoryPostgres(db *sql.DB) *FileRepositoryPostgres {
    return &FileRepositoryPostgres{
        db: db,
    }
}

func  (d *FileRepositoryPostgres) GetFilenamesByUserID(ctx context.Context, userID uuid.UUID) ([]string, error){

	q := "SELECT Filename from files where userID = $1"

	rows,err := d.db.QueryContext(ctx,q,userID)

	if(err!=nil){
		return []string{},err
	}
	defer rows.Close()
	var filenames[] string

	for rows.Next(){
		var f string
		if err := rows.Scan(&f); err != nil {
        	return []string{},err
    	}
		filenames = append(filenames, f)
	}

	fmt.Print(filenames)

	return filenames,nil

}