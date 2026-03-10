package main

import (
	"forum/internal/handlers"
	"forum/internal/database"
	"forum/internal/models"
	"forum/internal/server"
	"forum/internal/utils"
	"log"
	"os"
)

func main() {
	args := os.Args[1:]
	port, err := utils.GetPort(args)
	if err != nil {
		log.Fatal(err)
	}

	db, err := database.OpenConnection()
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	err = database.InitSchema(db)
	if err != nil {
		log.Fatal(err)
	}

	dbModel := &models.Database{
		Connection: db,
	}

	handler := handlers.Env {
		DB: dbModel,
	}

	err = server.StartServer(handler, port)
	if err != nil {
		log.Fatal(err)
	}
}
