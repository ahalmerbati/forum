package handlers

import "database/sql"

// Env holds the database connection (dependency) that is shared across the handlers
type Env struct {
	Database *sql.DB
}
