package models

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
	Post *Post
}

type ErrorView struct {
	BaseView
	ErrorCode int
	ErrorText string
}
