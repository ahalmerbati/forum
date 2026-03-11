package models

import (
	"database/sql"
	"errors"
	"fmt"
	"time"
)

// Session represents a user's active login state
type Session struct {
	ID        int
	Cookie    string
	ExpiresAt time.Time
	UserID    int
}

const sessionDuration = 24 * time.Hour

// CreateSession stores a new session token for a user
func (db *Database) CreateSession(userID int, cookie string) (*Session, error) {
	expiresAt := time.Now().Add(sessionDuration)
	session := &Session{Cookie: cookie, ExpiresAt: expiresAt, UserID: userID}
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

// GetUserIDFromSession retrieves the user ID associated with the given cookie.
// It returns 0, nil if the session is missing or expired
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

// DeleteSession removes the session associated with the given cookie from the database.
func (db *Database) DeleteSession(cookie string) error {
	_, err := db.Connection.Exec(`DELETE FROM sessions WHERE cookie = ?`, cookie)

	if err != nil {
		return fmt.Errorf("failed to delete session: %v", err)
	}

	return nil
}
