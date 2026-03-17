package server

import (
	"forum/internal/handlers"
	"forum/internal/utils"
	"net/http"
)

// RegisterRoutes initializes the application's request multiplexer and maps URL patterns to their respective middleware-wrapped handlers
func RegisterRoutes(env handlers.Env) *http.ServeMux {
	mux := http.NewServeMux()

	// Static file server for serving CSS, images, and other assets
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("./web/static/"))))

	mux.HandleFunc("/test500", func(w http.ResponseWriter, r *http.Request) {
        utils.RenderErrorTemplate(w, 500, 0)
    })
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
