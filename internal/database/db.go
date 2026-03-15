package database

import "database/sql"

// Database wraps a SQL database connection to provide a reciever for database operations
type Database struct {
    Connection *sql.DB
}