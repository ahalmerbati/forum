package server

import (
	"fmt"
	"net/http"
)

// StartServer configures the routes and begins listening for HTTP requests on the port
// It blocks until the server is shut down or an error occurs
func StartServer(port string) error {
	RegisterRoutes()
	fmt.Printf("Server starting on http://localhost%s\n", port)

	return http.ListenAndServe(port, nil)
}
