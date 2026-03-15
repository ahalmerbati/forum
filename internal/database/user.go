package database

import (
	"database/sql"
	"errors"
	"fmt"
	"forum/internal/models"
	"strings"

	"github.com/mattn/go-sqlite3"
	"golang.org/x/crypto/bcrypt"
)

// CreateUser hashes the password and inserts a new user record while handling unique constraint violations
func (db *Database) CreateUser(username, email, password string) error {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)

	if err != nil {
		return fmt.Errorf("could not hash password: %v", err)
	}

	_, err = db.Connection.Exec(`INSERT INTO users(username, email, password_hash) VALUES(?, ?, ?)`, username, email, hashedPassword)

	if err != nil {
		var sqErr sqlite3.Error
		if errors.As(err, &sqErr) {
			if sqErr.ExtendedCode == sqlite3.ErrConstraintUnique {
				if strings.Contains(sqErr.Error(), "users.email") {
					return fmt.Errorf("this email is already being used")
				}
				if strings.Contains(sqErr.Error(), "users.username") {
					return fmt.Errorf("this username already exists")
				}
			}
		}
		return fmt.Errorf("server error: %v", err)
	}
	return nil
}

// GetUserByEmail retrieves a user record from the database based on the provided email address
func (db *Database) GetUserByEmail(email string) (*models.User, error) {
	row := db.Connection.QueryRow(`SELECT id, username, email, password_hash FROM users WHERE email = ?`, email)

	user := &models.User{}

	err := row.Scan(&user.ID, &user.Username, &user.Email, &user.PasswordHash)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("database error: %v", err)
	}
	return user, nil
}

// GetUsernameByID fetches the username string associated with a specific numeric user ID
func (db *Database) GetUsernameByID(id int) (string, error) {
	row := db.Connection.QueryRow(`SELECT username FROM users WHERE id = ?`, id)

	var username string
	err := row.Scan(&username)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", nil
		}
		return "", fmt.Errorf("database error: %v", err)
	}

	return username, nil
}
