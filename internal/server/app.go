package server

import (
	"fmt"
	"forum/internal/database"
	"forum/internal/handlers"
	"forum/internal/utils"
)

// Run initializes all dependencies (DB, Templates) and starts the server
func Run(port string) error {
	// Initialize Database Connection
	db, err := database.OpenConnection()
	if err != nil {
		return fmt.Errorf("failed to open database: %v", err)
	}
	defer db.Close()

	// Set up Schema and Tables
	err = database.InitSchema(db)
	if err != nil {
		return fmt.Errorf("failed to initialize schema: %v", err)
	}

	// Inject Dependencies into Handlers
	env := handlers.Env{
		DB: &database.Database{
			Connection: db,
		},
	}

	// Initialize Templates to Memory
	err = utils.InitTemplates()
	if err != nil {
		return fmt.Errorf("failed to initialize templates: %v", err)
	}

	// Start the Server (Blocks until shutdown)
	return StartServer(env, port)
}
