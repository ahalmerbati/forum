package models

import (
    "time"
)

// Comment represents a user's response to a post, including metadata and author information
type Comment struct {
    ID         int
    Content    string
    CreatedAt  time.Time
    UserID     int
    PostID     int
    AuthorName string 
}