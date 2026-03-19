package models

import (
    "time"
)

// Post represents a forum entry created by a user, containing the main content and author metadata
type Post struct {
    ID         int
    Title      string
    Content    string
    CreatedAt  time.Time
    UserID     int
    AuthorName string 
    Categories []*Category
}

