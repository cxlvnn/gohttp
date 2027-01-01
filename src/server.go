package main

import (
	"errors"
	"fmt"
	"log"
	"net"
	"os"
	"strings"
	"time"
)

const TIMEOUT_DUR = 10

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

		err = connection.SetReadDeadline(time.Now().Add(TIMEOUT_DUR * time.Second))

		data := make([]byte, 2048)
		num, err := connection.Read(data)
		if err != nil {
			if errors.Is(err, os.ErrDeadlineExceeded) {
				send_request_timeout(connection)
				connection.Close()
				continue
			}
		}
		r.Connection = connection

		r.Raw = string(data[:num])
		err = r.parseRequest()
		if err != nil {
			if errors.Is(err, ErrBadRequest) {
				send_bad_request(connection)
				connection.Close()
				continue
			}
			if errors.Is(err, ErrNotImplemented) {
				connection.Close()
				continue
			}
			log.Fatal(err)
		}

		fmt.Printf("Read %d bytes\n", num)
		fmt.Println("-------")
		fmt.Println(strings.TrimSpace(r.Raw))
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
