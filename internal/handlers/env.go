package handlers

import (
	"forum/internal/database"
	"net/http"
)

// Env provides the handlers with access to shared application dependencies (the database)
type Env struct {
	DB *database.Database
}

// AuthenticatedHandler defines a function signature for handlers that require a validated user ID
type AuthenticatedHandler func(w http.ResponseWriter, r *http.Request, userID int)

