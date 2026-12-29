package main

import (
	"errors"
	"net"
	"strings"
)

var (
	ErrBadRequest     = errors.New("bad request")
	ErrNotImplemented = errors.New("not implemented")
)

type Request struct {
	Connection net.Conn
	Raw        string
	Method     string
	URI        string
	Body       string
	Headers    []string
}

func (r *Request) ParseRequest() error {
	// method
	switch {
	case strings.Contains(r.Raw, "GET"):
		r.Method = "GET"
	case strings.Contains(r.Raw, "HEAD"):
		r.Method = "HEAD"
	case strings.Contains(r.Raw, "POST"):
		r.Method = "POST"
	default:
		send_not_implemented(r.Connection)
		r.Connection.Close()
		return ErrNotImplemented
	}

	// uri
	if strings.Contains(r.Raw, "/") {
		slice := r.Raw[strings.Index(r.Raw, "/")+1:]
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

	lines := strings.Split(r.Raw, "\n")
	if len(lines) <= 2 {
		return ErrBadRequest
	}

	// headers (the second line until before the last 'line')
	r.Headers = lines[1 : len(lines)-1]
	if !slice_contains(r.Headers, "Host:") {
		send_bad_request(r.Connection)
	}

	// body (the last 'line')
	r.Body = lines[len(lines)-1]

	return nil
}
