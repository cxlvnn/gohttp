package main

import (
	"fmt"
	"net"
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

		resp_body := "Hello HTTP"
		response := "HTTP/1.1 200 OK\r\nContent-type: text/plain; charset=utf-8\r\nContent-length: " + strconv.Itoa(len(resp_body)) + "\r\n\r\n" + resp_body
		connection.Write([]byte(response))

		connection.Close()
	}
}
