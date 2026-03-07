package queries

import (
	"database/sql"
	"fmt"

	"golang.org/x/crypto/bcrypt"
)

// AddUser hashes the password and inserts the user into the database.
// It returns an error if there was an issue when hashing or executing the query.
func AddUser(username, email, password string, db *sql.DB) error {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("could not hash password: %v", err)
	}
	_, err = db.Exec(`INSERT INTO users (username, email, password_hash) VALUES(?, ?, ?)`, username, email, hashedPassword)
	if err != nil {
		return fmt.Errorf("could not execute INSERT user statement: %v", err)
	}
	return nil
}
