package postgresrepo

import(
	"database/sql"
)

type PostgressRepository struct{
	db *sql.DB
}

func NewPostgresRepository(db *sql.DB) *PostgressRepository {
    return &PostgressRepository{
        db: db,
    }
}