package server

import (
	"fmt"
	"forum/handlers"
	"net/http"
)

// StartServer starts the HTTP server on the given port
// It returns an error if the server fails to listen to the port and couldn't serve the request
func StartServer(port string) error {
	http.HandleFunc("/", handlers.HomeHandler)
	fmt.Println("Server starting on http://localhost" + port)

	return http.ListenAndServe(port, nil)
}
