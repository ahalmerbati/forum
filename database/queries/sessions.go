package queries

import (
	"database/sql"
	"fmt"
	"forum/database/models"
	"time"
)

// CreateSession inserts a new session into the database for the given user.
// It returns the created session or an error if the query fails.
func CreateSession(userID int, cookie string, db *sql.DB) (*models.Session, error) {
	expiresAt := time.Now().Add(time.Hour * 24)
	session := &models.Session{Cookie: cookie, ExpiresAt: expiresAt, UserID: userID}
	_, err := db.Exec(`INSERT INTO sessions(cookie, expires_at, user_id) VALUES(?, ?, ?)`, cookie, expiresAt, userID)
	if err != nil {
		return nil, fmt.Errorf("could not execute INSERT statement into sessions: %v", err)
	}

	return session, nil
}

// GetUserIDFromSession retrieves the user ID associated with the given cookie.
// It returns an error if no matching session is found or the query fails
func GetUserIDFromSession(cookie string, db *sql.DB) (int, error) {
	row := db.QueryRow(`SELECT user_id FROM sessions WHERE cookie = ?`, cookie)

	var userID int
	err := row.Scan(&userID)
	if err != nil {
		return 0, fmt.Errorf("could not find the session with the given cookie: %v", err)
	}

	return userID, nil
}
