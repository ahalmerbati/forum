package server

import (
	"forum/handlers"
	"net/http"
)

// RegisterRoutes binds all HTTP routes to their respective handlers
func RegisterRoutes() {
	http.HandleFunc("/", handlers.HomeHandler)
	http.HandleFunc("/register", handlers.RegisterHandler)
}
