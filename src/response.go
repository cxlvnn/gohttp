package main

import (
	"errors"
	"fmt"
	"net"
	"os"
)

var CRLF = "\r\n"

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
