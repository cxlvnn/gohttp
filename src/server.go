package main

import (
	"fmt"
	"log"
	"net"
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

		request, e := requestFromReader(connection)
		if e != nil {
			log.Fatal(e)
		}
		connection.Close()

		fmt.Println(request.ReqLine.Method)
		fmt.Println(request.ReqLine.RequestURI)
		fmt.Println(request.ReqLine.httpVersion)
	}
}
