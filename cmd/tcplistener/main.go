package main

import (
	"fmt"
	"httpfromtcp/internal/request"
	"net"
	"os"
)

func main() {
	listener, err := net.Listen("tcp", ":42069")
	if err != nil {
		fmt.Fprintf(os.Stderr, "\nerr: %v", err)
		return
	}

	defer listener.Close()

	for {
		conn, err := listener.Accept()
		if err != nil {
			fmt.Fprintf(os.Stderr, "\nerr: %v", err)
		}

		req, err := request.RequestFromReader(conn)
		if err != nil {
			fmt.Fprintf(os.Stderr, "\nerr: %v", err)
			return
		}

		fmt.Printf(
			"Request line:\n- Method: %s\n- Target: %s\n- Version: %s\n",
			req.RequestLine.Method,
			req.RequestLine.RequestTarget,
			req.RequestLine.HttpVersion,
		)

		headers := make([]byte, 0)
		for k, v := range req.Headers {
			headers = fmt.Appendf(headers, "- %s: %s\n", k, v)
		}
		fmt.Printf("Headers:\n%s", string(headers))

		fmt.Printf("Body:\n%s", string(req.Body))
	}
}
