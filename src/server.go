package main

import (
	"errors"
	"fmt"
	"log"
	"net"
	// "strings"
)

type Server struct {
	Address  string
	Listener net.Listener
}

func (s *Server) StartServer(address string) error {
	var err error
	s.Address = address
	s.Listener, err = net.Listen("tcp", s.Address)
	if err != nil {
		return err
	}

	return nil
}

func (s *Server) ServerListen() {
	for {
		defer s.Listener.Close()

		connection, err := s.Listener.Accept()
		if err != nil {
			panic(err)
		}

		r := Request{}
		r.Connection = connection
		data := make([]byte, 1048)
		num, err := connection.Read(data)

		r.Raw = string(data[:num])
		err = r.ParseRequest()
		if err != nil {
			if errors.Is(err, ErrBadRequest) {
				send_text(connection, 400, "bad request", []byte("<h1>400 - Bad Request</h1>"))
				connection.Close()
				continue
			}
			if errors.Is(err, ErrNotImplemented) {
				continue
			}
			log.Fatal(err)
		}

		fmt.Printf("Read %d bytes\n", num)
		fmt.Printf("%q\n", r.Raw)
		fmt.Println("-------")
		// fmt.Println(strings.TrimSpace(r.Raw))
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
