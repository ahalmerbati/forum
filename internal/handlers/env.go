package handlers

import (
	"forum/internal/models"
)

// Env provides the handlers with access to shared application dependencies
type Env struct {
	DB *models.Database
}
