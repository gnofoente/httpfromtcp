package main

import (
	"httpfromtcp/internal/request"
	"httpfromtcp/internal/server"
	"io"
	"log"
	"os"
	"os/signal"
	"syscall"
)

const port = 42069

func main() {
	handler := server.Handler(func(w io.Writer, r *request.Request) *server.HandlerError {
		switch r.RequestLine.RequestTarget {
		case "/yourproblem":
			return server.NewHandlerError(400, "Your problem is not my problem\n")

		case "/myproblem":
			return server.NewHandlerError(500, "Woopsie, my bad\n")
		}

		w.Write([]byte("All good, frfr\n"))
		return nil
	})

	sv, err := server.Serve(port, &handler)
	if err != nil {
		log.Fatalf("starting server: %v", err)
	}
	defer sv.Close()
	log.Println("server started on port", port)

	sigChan := make(chan os.Signal, 5)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan
	log.Println("server gracefully stopped")
}
