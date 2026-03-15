package database

import (
	"database/sql"
	"errors"
	"fmt"
	"forum/internal/models"
	"time"
)

const sessionDuration = 24 * time.Hour

// CreateSession stores a new session token for a user in the database with a set expiration time
func (db *Database) CreateSession(userID int, cookie string) (*models.Session, error) {
	expiresAt := time.Now().Add(sessionDuration)
	session := &models.Session{Cookie: cookie, ExpiresAt: expiresAt, UserID: userID}
	result, err := db.Connection.Exec(`INSERT INTO sessions(cookie, expires_at, user_id) VALUES(?, ?, ?)`, cookie, expiresAt, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to create session: %v", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("failed to get last insert id: %v", err)
	}
	session.ID = int(id)

	return session, nil
}

// GetUserIDFromSession retrieves the user ID associated with a cookie and validates its expiration
func (db *Database) GetUserIDFromSession(cookie string) (int, error) {
	row := db.Connection.QueryRow(`SELECT user_id, expires_at FROM sessions WHERE cookie = ?`, cookie)

	var userID int
	var expiresAt time.Time

	err := row.Scan(&userID, &expiresAt)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, nil
		}
		return 0, fmt.Errorf("database error: %v", err)
	}

	if time.Now().After(expiresAt) {
		return 0, nil
	}

	return userID, nil
}

// DeleteSession removes a session entry from the database using its cookie token
func (db *Database) DeleteSession(cookie string) error {
	_, err := db.Connection.Exec(`DELETE FROM sessions WHERE cookie = ?`, cookie)

	if err != nil {
		return fmt.Errorf("failed to delete session: %v", err)
	}

	return nil
}
