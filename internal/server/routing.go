package server

import (
	"forum/internal/handlers"
	"net/http"
)

// RegisterRoutes initializes a new ServeMux and maps URL patterns to handlers using Env
func RegisterRoutes(env handlers.Env) *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("/", env.SessionMiddleware(env.HomeHandler))
	mux.HandleFunc("/post/", env.SessionMiddleware(env.ViewPostHandler))
	mux.HandleFunc("/login", env.SessionMiddleware(env.LoginHandler))
	mux.HandleFunc("/register", env.SessionMiddleware(env.RegisterHandler))

	mux.HandleFunc("/logout", env.AuthMiddleware(env.LogoutHandler))
	mux.HandleFunc("/post", env.AuthMiddleware(env.CreatePostHandler))
	mux.HandleFunc("/comment", env.AuthMiddleware(env.CommentHandler))
	mux.HandleFunc("/post-like", env.AuthMiddleware(env.PostLikeHandler))
	mux.HandleFunc("/comment-like", env.AuthMiddleware(env.CommentLikeHandler))

	return mux
}
