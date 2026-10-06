package main

import (
	"fmt"
	"httpfromtcp/internal/headers"
	"httpfromtcp/internal/request"
	"httpfromtcp/internal/response"
	"httpfromtcp/internal/server"
	"io"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
)

const port = 42069

const htmlBadRequest = `
<html>
  <head>
    <title>400 Bad Request</title>
  </head>
  <body>
    <h1>Bad Request</h1>
    <p>Your request honestly kinda sucked.</p>
  </body>
</html>
`

const htmlInternalServerError = `
<html>
  <head>
    <title>500 Internal Server Error</title>
  </head>
  <body>
    <h1>Internal Server Error</h1>
    <p>Okay, you know what? This one is on me.</p>
  </body>
</html>
`

const htmlOk = `
<html>
  <head>
    <title>200 OK</title>
  </head>
  <body>
    <h1>Success!</h1>
    <p>Your request was an absolute banger.</p>
  </body>
</html>
`

const streamHost = "https://httpbingo.org/stream/"

func main() {
	handler := server.Handler(func(w *response.Writer, r *request.Request) {
		var statusCode response.StatusCode
		var body []byte

		if strings.HasPrefix(r.RequestLine.RequestTarget, "/httpbin/stream/") {
			handleHttpBin(w, r)
			return
		}

		switch r.RequestLine.RequestTarget {
		case "/yourproblem":
			statusCode = 400
			body = []byte(htmlBadRequest)

		case "/myproblem":
			statusCode = 500
			body = []byte(htmlInternalServerError)
		default:
			statusCode = 200
			body = []byte(htmlOk)
		}

		h := headers.New()
		h.Set("Connection", "close")
		h.Set("Content-Type", "text/html")
		h.Set("Content-Length", strconv.Itoa(len(body)))

		w.WriteStatusLine(statusCode)
		w.WriteHeaders(h)
		w.WriteBody(body)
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

func handleHttpBin(w *response.Writer, r *request.Request) {
	h := headers.New()
	countStr := strings.TrimPrefix(r.RequestLine.RequestTarget, "/httpbin/stream/")

	resp, err := http.Get(streamHost + countStr)
	if err != nil {
		fmt.Println("error: ", err)
	}
	defer resp.Body.Close()

	h.Set("Content-Type", "text/plain")
	h.Set("Connection", "close")
	h.Set("Transfer-Encoding", "chunked")
	w.WriteStatusLine(200)
	w.WriteHeaders(h)

	buf := make([]byte, 32)

	for {
		n, err := resp.Body.Read(buf)
		if n > 0 {
			_, err := w.WriteChunkedBody(buf[:n])
			if err != nil {
				fmt.Println("write error:", err)
			}
		}

		if err == io.EOF {
			break
		}

		if err != nil {
			fmt.Println("read error:", err)
		}
	}

	w.WriteChunkedBodyDone()
}
