package main

import (
	"forum/database"
	"forum/server"
	"forum/utils"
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

	server.RegisterRoutes(db)

	err = server.StartServer(port)
	if err != nil {
		log.Fatal(err)
	}
}
