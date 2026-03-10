package server

import (
	"fmt"
	"forum/internal/handlers"
	"net/http"
	"time"
)

// StartServer initalizes and runs the HTTP server with custom timeouts and routing
// It blocks until the server is shut down or returns an error
func StartServer(env handlers.Env, port string) error {
	srv := &http.Server{
		Addr:         port,
		Handler:      RegisterRoutes(env),
		ReadTimeout:  time.Second * 10,
		WriteTimeout: time.Second * 10,
		IdleTimeout:  time.Minute * 2,
	}
	fmt.Printf("Server starting on http://localhost%s\n", port)

	return srv.ListenAndServe()
}
