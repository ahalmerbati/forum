package handlers

import (
	"forum/internal/models"
	"net/http"
)

// Env provides the handlers with access to shared application dependencies
type Env struct {
	DB *models.Database
}

// AuthenticatedHandler is a function type that takes userID as an extra parameter
type AuthenticatedHandler func(w http.ResponseWriter, r *http.Request, userID int)

