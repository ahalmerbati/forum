package database

import (
	"database/sql"
	"fmt"

	_ "github.com/mattn/go-sqlite3"
)

// OpenConnection establishes a connection with the database and returns it
// It returns an error if the database could not be opened or if it could not be pinged
func OpenConnection() (*sql.DB, error) {
	db, err := sql.Open("sqlite3", "./database")
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %v", err)
	}

	err = db.Ping()
	if err != nil {
		return nil, fmt.Errorf("failed to ping database: %v", err)
	}
	return db, nil
}
