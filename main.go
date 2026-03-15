package main

import (
	"forum/internal/server"
	"forum/internal/utils"
	"log"
	"os"
)

func main() {
	port, err := utils.GetPort(os.Args[1:])
	if err != nil {
		log.Fatal(err)
	}

	err = server.Run(port)
	if err != nil {
		log.Fatal(err)
	}
}
