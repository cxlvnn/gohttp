package main

import (
	"errors"
	"fmt"
	"log"
	"net"
	"os"
	"strings"
)

var CRLF = "\r\n"

type Server struct {
	Address  string
	Listener net.Listener
}

func (s *Server) startServer() error {
	var err error
	s.Listener, err = net.Listen("tcp", s.Address)
	if err != nil {
		return err
	}

	return nil
}

func (s *Server) serverListen() {
	for {
		connection, err := s.Listener.Accept()
		if err != nil {
			panic(err)
		}

		data := make([]byte, 1048)
		num, err := connection.Read(data)
		r, err := parseRequest(string(data))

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

type Request struct {
	Raw     string
	Method  string
	URI     string
	Body    string
	Headers []string
}

type Response struct {
	Status  int
	Message string
	Type    string
	Body    []byte
	Length  int
}

func send_response(connection net.Conn, resp Response) {
	headers := fmt.Sprintf(
		"HTTP/1.1 %d %s%sContent-type: %s%sContent-length: %d%s%s",
		resp.Status, resp.Message, CRLF,
		resp.Type, CRLF,
		resp.Length, CRLF,
		CRLF,
	)

	response := append([]byte(headers), resp.Body...)

	connection.Write(response)
}

func send_text(connection net.Conn, status int, message string, body []byte) {
	resp := Response{
		Status:  status,
		Message: message,
		Type:    "text/html",
		Body:    body,
		Length:  len(body),
	}

	send_response(connection, resp)
}

func parseRequest(raw string) (Request, error) {
	var r Request
	r.Raw = raw

	// method
	if strings.Contains(raw, "GET") {
		r.Method = "GET"
	}
	if strings.Contains(raw, "POST") {
		r.Method = "POST"
	}

	// uri
	if strings.Contains(raw, "/") {
		slice := raw[strings.Index(raw, "/")+1:]
		for _, char := range slice {
			if char == ' ' {
				break
			}
			r.URI += string(char)
		}
	}
	// if empty then make it '/'
	if len(r.URI) == 0 {
		r.URI = "/"
	}

	lines := strings.Split(raw, "\n")
	// headers (the second line until before the last 'line')
	r.Headers = lines[1 : len(lines)-2]

	// body (the last 'line')
	r.Body = lines[len(lines)-1]

	return r, nil
}

func send_file_n_close(connection net.Conn, path string) {
	if len(path) <= 1 {
		connection.Close()
	}

	data, err := os.ReadFile(path[0:])
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			send_text(connection, 404, "Not Found", []byte("<h1>404 - Not Found</h1>"))
		}
		if errors.Is(err, os.ErrPermission) {
			send_text(connection, 403, "Forbidden", []byte("<h1>403 - Forbidden</h1>"))
		}
		send_text(connection, 500, "Internal Server Error", []byte("<h1>500 - Internal Server Error</h1>"))
	}

	resp := Response{
		Status:  200,
		Message: "OK",
		Type:    "application/octet-stream",
		Body:    data,
		Length:  len(data),
	}
	send_response(connection, resp)
	connection.Close()
}

func main() {
	server := Server{
		Address: "localhost:9090",
	}
	if err := server.startServer(); err != nil {
		log.Fatal(err)
	}
	defer server.Listener.Close()

	server.serverListen()
}
