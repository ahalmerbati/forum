package queries

import (
	"database/sql"
	"fmt"
	"forum/database/models"
	"strings"

	"golang.org/x/crypto/bcrypt"
)

// AddUser hashes the password and inserts the user into the database.
// It returns an error if there was an issue when hashing or executing the query.
func AddUser(username, email, password string, db *sql.DB) error {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("could not hash password: %v", err)
	}
	_, err = db.Exec(`INSERT INTO users(username, email, password_hash) VALUES(?, ?, ?)`, username, email, hashedPassword)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE") && strings.Contains(err.Error(), "users.email") {
			return fmt.Errorf("this email is already being used. please try another email.")
		}
		if strings.Contains(err.Error(), "UNIQUE") && strings.Contains(err.Error(), "users.username") {
			return fmt.Errorf("this username is already being used. please try another username.")
		}
		return fmt.Errorf("error inserting user into the database")
	}
	return nil
}

// GetUserByEmail retrieves a user from the database by their email address.
// It returns an error if no matching user is found or the query fails.
func GetUserByEmail(email string, db *sql.DB) (*models.User, error) {
	row := db.QueryRow(`SELECT * FROM users WHERE email = ?`, email)
	user := &models.User{}
	err := row.Scan(&user.ID, &user.Username, &user.Email, &user.PasswordHash)
	if err != nil {
		return nil, fmt.Errorf("could not execute SELECT user by email statement: %v", err)
	}
	return user, nil
}
