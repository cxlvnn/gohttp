package main

import (
	"strings"
)

type Request struct {
	Raw     string
	Method  string
	URI     string
	Body    string
	Headers []string
}

func ParseRequest(raw string) (Request, error) {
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
