package models

// Category represents a topic or label that can be assigned to a post
type Category struct {
    ID           int
    CategoryType string
}

// PostCategory represents the many-to-many relationship between a post and a category
type PostCategory struct {
    PostID     int
    CategoryID int
}