package server

import (
	"httpfromtcp/internal/request"
	"io"
)

func NewHandlerError(statusCode int, message string) *HandlerError {
	return &HandlerError{
		StatusCode: statusCode,
		Message:    message,
	}
}

type HandlerError struct {
	StatusCode int
	Message    string
}

func (he *HandlerError) Error() string {
	return he.Message
}

type Handler func(w io.Writer, req *request.Request) *HandlerError
