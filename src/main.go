package main

import (
	"log"
)

func main() {
	server := Server{
		Address: "localhost:9090",
	}
	if err := server.StartServer(); err != nil {
		log.Fatal(err)
	}
	defer server.Listener.Close()

	server.ServerListen()
}
