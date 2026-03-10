package models

import "database/sql"

// Database wraps the sql.DB connection to provide a reciever for all operations
type Database struct {
	Connection *sql.DB
}
