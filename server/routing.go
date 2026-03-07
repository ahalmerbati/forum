package server

import (
	"database/sql"
	"forum/handlers"
	"net/http"
)

// RegisterRoutes binds all HTTP routes to their respective handlers
func RegisterRoutes(db *sql.DB) {
	http.HandleFunc("/", handlers.HomeHandler)
	env := handlers.Env{Database: db}
	http.HandleFunc("/register", env.RegisterHandler)
}
