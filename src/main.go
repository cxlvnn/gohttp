package main

import (
	"log"
)

func main() {
	var server Server
	err := server.StartServer("localhost:9090")
	if err != nil {
		log.Fatal(err)
	}

	server.ServerListen()
}
