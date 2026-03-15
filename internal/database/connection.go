package database

import (
	"database/sql"
	"fmt"

	_ "github.com/mattn/go-sqlite3"
)

// OpenConnection opens the SQLite database file, verifies the connection and enables foreign key support
func OpenConnection() (*sql.DB, error) {
	db, err := sql.Open("sqlite3", "./data/forum.db")
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %v", err)
	}

	err = db.Ping()
	if err != nil {
		return nil, fmt.Errorf("failed to ping database: %v", err)
	}

	_, err = db.Exec(`PRAGMA foreign_keys = ON;`)
	if err != nil {
		return nil, fmt.Errorf("failed enabling foreign key constraints: %v", err)
	}
	return db, nil
}
