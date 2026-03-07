package models

import "time"

type Session struct {
	ID         int
	Cookie     string
	ExpiresAt time.Time
	UserID int
}