package repository
import (
	"fmt"
	"context"
)

func  (d *PostgressRepository) GetFilenamesByUserID(ctx context.Context, userID string) ([]string, error){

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