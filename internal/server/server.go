package server

import (
	"bytes"
	"errors"
	"httpfromtcp/internal/request"
	"httpfromtcp/internal/response"
	"io"

	"fmt"
	"log"
	"net"
)

type Server struct {
	listener net.Listener
	handler  Handler
}

func Serve(port int, h *Handler) (*Server, error) {
	addr := fmt.Sprintf("localhost:%d", port)
	listener, err := net.Listen("tcp4", addr)
	if err != nil {
		return nil, fmt.Errorf("listen on %s: %w", addr, err)
	}
	server := &Server{listener: listener, handler: *h}
	go server.listen()

	return server, nil
}

func (s *Server) listen() {
	for {
		conn, err := s.listener.Accept()

		if err != nil {
			if errors.Is(err, net.ErrClosed) {
				return
			}

			log.Printf("failed to listen: %v", err)
			return
		}

		go s.handle(conn)
	}
}

func (s *Server) handle(c net.Conn) {
	defer c.Close()

	req, err := request.RequestFromReader(c)
	if err != nil {
		log.Printf("failed to read request %v", err)
		return
	}

	buf := bytes.NewBuffer(nil)
	if handlerErr := s.handler(buf, req); handlerErr != nil {
		writeError(c, handlerErr)
		return
	}

	if err := response.WriteStatusLine(c, 200); err != nil {
		log.Printf("failed to write status line: %v", err)
		return
	}

	defaultHeaders := response.GetDefaultHeaders(buf.Len())

	if err := response.WriteHeaders(c, defaultHeaders); err != nil {
		log.Printf("failed to write headers: %v", err)
		return
	}

	c.Write(buf.Bytes())
}

func (s *Server) Close() error {
	return s.listener.Close()
}

func writeError(w io.Writer, e *HandlerError) {
	msg := []byte(e.Message)
	if err := response.WriteStatusLine(w, response.StatusCode(e.StatusCode)); err != nil {
		log.Printf("failed to write status line: %v", err)
		return
	}

	defaultHeaders := response.GetDefaultHeaders(len(msg))

	if err := response.WriteHeaders(w, defaultHeaders); err != nil {
		log.Printf("failed to write headers: %v", err)
		return
	}

	w.Write([]byte(e.Message))
}
