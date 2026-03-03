package main

import (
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

	err = server.StartServer(port)
	if err != nil {
		log.Fatal(err)
	}
}
