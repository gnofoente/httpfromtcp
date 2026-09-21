package server

import (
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
	server.listen()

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
	data := ("HTTP/1.1 200 OK\r\n" +
		"Content-Type: text/plain\r\n" +
		"Content-Length: 13\r\n\r\n" +
		"Hello World!\n")

	_, err := c.Write([]byte(data))
	if err != nil {
		log.Fatalf("failed to write response: %v", err)
	}

	c.Close()
}

func (s *Server) Close() error {
	return s.listener.Close()
}
