package main

import (
	"bytes"
	"errors"
	"io"
)

type parserState string

const (
	StateInit parserState = "init"
	StateDone parserState = "done"
)

var (
	ErrBadRequest     = errors.New("bad request")
	ErrNotImplemented = errors.New("not implemented")
)

type RequestLine struct {
	Method      string
	RequestURI  string
	httpVersion string
}

type Request struct {
	Raw     string
	ReqLine RequestLine
	State   parserState
	// Headers map[string]string
	// Body    []byte
}

func newRequest() *Request {
	return &Request{
		State: StateInit,
	}
}

func parseRequestLine(raw []byte) (*RequestLine, int, error) {
	before, after, ok := bytes.Cut(raw, []byte(CRLF))
	if !ok {
		return nil, len(raw), ErrBadRequest
	}

	requestLine := before
	restOfMsg := after

	parts := bytes.Split(requestLine, []byte(" "))
	if len(parts) != 3 {
		return nil, 0, ErrBadRequest
	}

	httpVersion := bytes.Split(parts[2], []byte("/"))
	if len(httpVersion) != 2 || string(httpVersion[0]) != "HTTP" || string(httpVersion[1]) != "1.1" {
		return nil, len(raw), ErrBadRequest
	}

	reqLine := RequestLine{
		Method:      string(parts[0]),
		RequestURI:  string(parts[1]),
		httpVersion: string(httpVersion[1]),
	}

	return &reqLine, len(restOfMsg), nil
}

func requestFromReader(reader io.Reader) (*Request, error) {
	request := newRequest()
	buf := make([]byte, 1024)
	for {
		n, err := reader.Read(buf)
		if bytes.Contains(buf[:n], []byte("\r\n")) {
			continue
		}

		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}

	}

	requestLine, _, err := parseRequestLine(buf)
	if err != nil {
		return nil, err
	}

	request.ReqLine = *requestLine

	return request, nil
}
