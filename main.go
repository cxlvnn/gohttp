package main

import (
	"errors"
	"fmt"
	"net"
	"os"
	"strconv"
	"strings"
)

const (
	serverAddr string = "localhost:9090"
)

type Request struct {
	Raw     string
	Method  string
	URI     string
	Headers []string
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

	// headers
	headers := raw[strings.Index(raw, "\n")+1:]
	r.Headers = strings.Split(headers, "\r\n")

	return r, nil
}

func send_file_n_close(connection net.Conn, path string) {
	if len(path) <= 1 {
		connection.Close()
	}

	data, err := os.ReadFile(path[0:])
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			temp := "<h1>404 - Not Found</h1>"
			response_line := []byte("HTTP/1.1 404 Not Found\r\nContent-type: text/html\r\nContent-length: " + strconv.Itoa(len(temp)) + "\r\n\r\n")
			response := append(response_line, temp...)
			connection.Write(response)
		}
	}

	response_line := []byte("HTTP/1.1 200 OK\r\nContent-type: application/octet-stream\r\nContent-length: " + strconv.Itoa(len(data)) + "\r\n\r\n")
	response := append(response_line, data...)
	connection.Write(response)
	connection.Close()
}

func main() {
	ln, err := net.Listen("tcp", serverAddr)
	if err != nil {
		panic(err)
	}
	defer ln.Close()

	for {
		connection, err := ln.Accept()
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

		if r.URI != "/" {
			send_file_n_close(connection, r.URI)
		}

		connection.Close()
	}
}
