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
	// check if the file is a directory
	fileInfo, err := os.Stat(path[0:])
	if err != nil {
		if errors.Is(err, os.ErrNotExist) || errors.Is(err, os.ErrPermission) {
			send_not_found(connection)
			return
		}
		send_internal_server_error(connection)
		connection.Close()
		return
	}
	if fileInfo.IsDir() {
		send_not_found(connection)
		return
	}

	data, err := os.ReadFile(path[0:])
	if err != nil {
		if errors.Is(err, os.ErrNotExist) || errors.Is(err, os.ErrPermission) {
			send_not_found(connection)
		} else {
			send_internal_server_error(connection)
		}
		connection.Close()
		return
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

// 4xx - Client Error
func send_bad_request(connection net.Conn) {
	send_text(connection, 400, "Bad Request", []byte("<h1>400 - Bad Request</h1>"))
}

func send_not_found(connection net.Conn) {
	send_text(connection, 404, "Not Found", []byte("<h1>404 - Not Found</h1>"))
}

func send_request_timeout(connection net.Conn) {
	send_text(connection, 408, "Request Timeout", []byte("<h1>408 - Request Timeout</h1>"))
}

// 5xx - Server Error
func send_not_implemented(connection net.Conn) {
	send_text(connection, 501, "Not Implemented", []byte("<h1>501 - Not Implemented</h1>"))
}

func send_internal_server_error(connection net.Conn) {
	send_text(connection, 500, "Internal Server Error", []byte("<h1>500 - Internal Server Error</h1>"))
}
