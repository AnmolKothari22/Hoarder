package database

import(
	"context"
	"time"
	"errors"
	"database/sql"
)

func openDB(driver, dsn string) (*sql.DB, error) {
	if dsn == "" {
		return nil, errors.New("DSN is empty")
	}

	db, err := sql.Open(driver, dsn)
	if err != nil {
		return nil, err
	}

	// Pool tuning: bound connections and recycle them.
	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(30 * time.Minute)
	
	// Fail fast if the DB is unreachable.
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}