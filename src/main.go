package main

import (
	"fmt"
	"log"
)

func main() {
	var server Server
	err := server.StartServer("localhost:9090")
	if err != nil {
		log.Fatal(err)
	} else {
		fmt.Printf("Listening at: %s\n", server.Listener.Addr())
	}

	server.ServerListen()
}
