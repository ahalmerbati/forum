package models

// BaseView contains common data fields shared across most page templates, such as authentication status
type BaseView struct {
    LoggedIn bool
}

// HomeView represents the data required to render the main forum landing page, including filtered posts
type HomeView struct {
    BaseView
    Posts         []*Post
    AllCategories []*Category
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
}

// ErrorView provides the necessary context for rendering custom error pages with specific status codes
type ErrorView struct {
    BaseView
    ErrorCode int
    ErrorText string
}

// CommentView represents a flattened version of a comment specifically formatted for display in templates
type CommentView struct {
    BaseView
    ID           int
    Username     string
    Content      string
    CreatedAt    string
    LikeCount    int
    DislikeCount int
}