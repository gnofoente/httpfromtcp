package server

import (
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
		log.Fatalf("Error listening: %v", err)
	}
	server := &Server{listener: listener}
	go server.listen()

	return server, nil
}

func (s *Server) listen() {
	for {
		conn, err := s.listener.Accept()
		if err != nil {
			log.Fatalf("failed to listen: %v", err)
			return
		}

		go s.handle(conn)
	}
}

func (s *Server) handle(c net.Conn) {
	if err := response.WriteStatusLine(c, 200); err != nil {
		log.Fatalf("failed to write status line: %v", err)
	}

	defaultHeaders := response.GetDefaultHeaders(0)

	if err := response.WriteHeaders(c, defaultHeaders); err != nil {
		log.Fatalf("failed to write headers: %v", err)
	}

	if err := c.Close(); err != nil {
		log.Fatalf("failed to close connection: %v", err)
	}
}

func (s *Server) Close() error {
	return s.listener.Close()
}
