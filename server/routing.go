package server

import (
	"database/sql"
	"forum/handlers"
	"net/http"
)

// RegisterRoutes binds all HTTP routes to their respective handlers
func RegisterRoutes(db *sql.DB) {
	http.HandleFunc("/", handlers.HomeHandler)
	handler := handlers.Env{Database: db}
	http.HandleFunc("/register", handler.RegisterHandler)
	http.HandleFunc("/login", handler.LoginHandler)
}
