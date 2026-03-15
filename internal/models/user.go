package models

// User represents a registered member of the forum, storing their credentials and profile information
type User struct {
    ID           int
    Username     string
    Email        string
    PasswordHash string
}