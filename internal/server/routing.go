package server

import (
	"forum/internal/handlers"
	"net/http"
)

// RegisterRoutes initializes the application's request multiplexer and maps URL patterns to their respective middleware-wrapped handlers
func RegisterRoutes(env handlers.Env) *http.ServeMux {
	mux := http.NewServeMux()

	// Public routes with session identification
	mux.HandleFunc("/", env.SessionMiddleware(env.HomeHandler))
	mux.HandleFunc("/post/", env.SessionMiddleware(env.ViewPostHandler))
	mux.HandleFunc("/login", env.SessionMiddleware(env.LoginHandler))
	mux.HandleFunc("/register", env.SessionMiddleware(env.RegisterHandler))

	// Protected routes requiring authentication
	mux.HandleFunc("/logout", env.AuthMiddleware(env.LogoutHandler))
	mux.HandleFunc("/post", env.AuthMiddleware(env.CreatePostHandler))
	mux.HandleFunc("/comment", env.AuthMiddleware(env.CommentHandler))
	mux.HandleFunc("/post-like", env.AuthMiddleware(env.PostLikeHandler))
	mux.HandleFunc("/comment-like", env.AuthMiddleware(env.CommentLikeHandler))

	return mux
}
