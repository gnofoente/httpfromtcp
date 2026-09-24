package server

import (
	"errors"
	"httpfromtcp/internal/response"

	"fmt"
	"log"
	"net"
)

type Server struct {
	listener net.Listener
}

func Serve(port int) (*Server, error) {
	addr := fmt.Sprintf("localhost:%d", port)
	listener, err := net.Listen("tcp4", addr)
	if err != nil {
		return nil, fmt.Errorf("listen on %s: %w", addr, err)
	}
	server := &Server{listener: listener}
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
	if err := response.WriteStatusLine(c, 200); err != nil {
		log.Printf("failed to write status line: %v", err)
		return
	}

	defaultHeaders := response.GetDefaultHeaders(0)

	if err := response.WriteHeaders(c, defaultHeaders); err != nil {
		log.Printf("failed to write headers: %v", err)
		return
	}
}

func (s *Server) Close() error {
	return s.listener.Close()
}
