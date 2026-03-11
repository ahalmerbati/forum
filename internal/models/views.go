package models

import "time"

// BaseView contains data that is reused by most pages
type BaseView struct {
	LoggedIn bool
}

type HomeView struct {
	BaseView
	Posts []*Post
}

type PostView struct {
	BaseView
	Post     *Post
	Comments []*CommentView
}

type ErrorView struct {
	BaseView
	ErrorCode int
	ErrorText string
}

type CommentView struct {
	Username string 
	Content string
	CreatedAt time.Time
}
