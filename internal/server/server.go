package server

import (
	"fmt"
	"forum/internal/handlers"
	"net/http"
	"time"
)

// StartServer configures and launches the HTTP server with defined timeouts and route registration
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
