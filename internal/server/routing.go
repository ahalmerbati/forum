package server

import (
	"forum/internal/handlers"
	"net/http"
)

// RegisterRoutes initializes a new ServeMux and maps URL patterns to handlers using Env
func RegisterRoutes(env handlers.Env) *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("/", env.HomeHandler)
	mux.HandleFunc("/register", env.RegisterHandler)
	mux.HandleFunc("/login", env.LoginHandler)
	mux.HandleFunc("/logout", env.LogoutHandler)
	mux.HandleFunc("/post", env.CreatePostHandler)
	mux.HandleFunc("/post/", env.ViewPostHandler)
	mux.HandleFunc("/comment", env.CommentHandler)
	mux.HandleFunc("/post-like", env.PostLikeHandler)
	mux.HandleFunc("/comment-like", env.CommentLikeHandler)

	return mux
}
