package server

import (
	"fmt"
	"forum/handlers"
	"net/http"
)

// StartServer configures the routes and begins listening for HTTP requests on the port
// It blocks until the server is shut down or an error occurs
func StartServer(port string) error {
	http.HandleFunc("/", handlers.HomeHandler)
	fmt.Printf("Server starting on http://localhost%s\n", port)

	return http.ListenAndServe(port, nil)
}
