package main

import (
	"fmt"
	"net"
)

type Server struct {
	Address  string
	Listener net.Listener
}

func (s *Server) StartServer() error {
	var err error
	s.Listener, err = net.Listen("tcp", s.Address)
	if err != nil {
		return err
	}

	return nil
}

func (s *Server) ServerListen() {
	for {
		connection, err := s.Listener.Accept()
		if err != nil {
			panic(err)
		}

		data := make([]byte, 1048)
		num, err := connection.Read(data)
		r, err := ParseRequest(string(data))

		fmt.Printf("Read %d bytes\n", num)
		fmt.Println("-------")
		fmt.Println(r.Raw)
		fmt.Println("-------")
		fmt.Printf("Method: %s\n", r.Method)
		fmt.Printf("URI: %s\n", r.URI)
		fmt.Println("Headers:")
		for _, header := range r.Headers {
			fmt.Printf("%s\n", header)
		}
		fmt.Printf("Body: %s\n", r.Body)

		if r.URI != "/" {
			send_file_n_close(connection, r.URI)
		}

		send_text(connection, 200, "OK", []byte("<h1>Hello world</h1>"))

		connection.Close()
	}
}
