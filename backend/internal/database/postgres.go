package database

import (
	"database/sql"
	"os"
	_ "github.com/jackc/pgx/v5/stdlib"
)


func ConnectPostgres()(*sql.DB, error){
	db, err := openDB("pgx", os.Getenv("POSTGRES_DSN"))
    if err != nil {
        return nil, err
    }
	err = db.Ping()
	if err!=nil{
		return nil,err
	}
	return db,err
}
