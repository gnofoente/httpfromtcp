package server

import (
	"httpfromtcp/internal/request"
	"io"
)

type HandlerError struct {
	StatusCode int
	Message    string
}

func (he *HandlerError) Error() string {
	return he.Message
}

type Handler func(w io.Writer, req *request.Request) *HandlerError
