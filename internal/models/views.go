package models

// BaseView contains data that is reused by most pages
type BaseView struct {
	LoggedIn bool
}

type HomeView struct {
	BaseView
	Posts []*Post
	AllCategories []*Category
}

type PostView struct {
	BaseView
	Post         *Post
	Comments     []*CommentView
	LikeCount    int
	DislikeCount int
	AllCategories []*Category
	PostCategories []*Category
}

type ErrorView struct {
	BaseView
	ErrorCode int
	ErrorText string
}

type CommentView struct {
	BaseView
	ID           int
	Username     string
	Content      string
	CreatedAt    string
	LikeCount    int
	DislikeCount int
}

