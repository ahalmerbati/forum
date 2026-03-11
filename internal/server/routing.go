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
	mux.HandleFunc("/post", env.PostHandler)
	mux.HandleFunc("/post/", env.ViewPostHandler)
	mux.HandleFunc("/comment", env.CommentHandler)

	return mux
}
