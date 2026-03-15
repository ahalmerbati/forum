package models

import (
	"time"
)

// Session represents an active authentication token and its expiration state for a specific user
type Session struct {
	ID        int
	Cookie    string
	ExpiresAt time.Time
	UserID    int
}
