package models

import "time"

// BaseView contains common data fields shared across most page templates, such as authentication status
type BaseView struct {
	LoggedIn     bool
	Username     string
	ShowWelcome  bool
	ErrorMessage string
}

// HomeView represents the data required to render the main forum landing page, including filtered posts
type HomeView struct {
	BaseView
	Posts         []*Post
	AllCategories []*Category
	PageTitle     string
}

// PostView contains the detailed data for a single post page, including its comments and reaction counts
type PostView struct {
	BaseView
	Post           *Post
	Comments       []*CommentView
	LikeCount      int
	DislikeCount   int
	AllCategories  []*Category
	PostCategories []*Category
	PageTitle      string
}

// ErrorView provides the necessary context for rendering custom error pages with specific status codes
type ErrorView struct {
	BaseView
	ErrorCode int
	ErrorText string
	Message   string
}

// CommentView represents a flattened version of a comment specifically formatted for display in templates
type CommentView struct {
	ID           int
	Username     string
	Content      string
	CreatedAt    time.Time
	LikeCount    int
	DislikeCount int
}

// RegisterView provides the specific fields needed to repopulate the register form upon authentication failure
type RegisterView struct {
	BaseView
	UsernameValue string
	EmailValue    string
}

// LoginView provides the specific fields needed to repopulate the login form upon authentication failure
type LoginView struct {
	BaseView
	IdentifierValue string
}
