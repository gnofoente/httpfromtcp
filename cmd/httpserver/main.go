package main

import (
	"crypto/sha256"
	"encoding/hex"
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

const httpBinHost = "https://httpbingo.org"

func main() {
	handler := server.Handler(func(w *response.Writer, r *request.Request) {
		var statusCode response.StatusCode
		var body []byte

		if strings.HasPrefix(r.RequestLine.RequestTarget, "/httpbin/stream/") {
			handleHttpBin(w, r)
			return
		}

		if strings.HasPrefix(r.RequestLine.RequestTarget, "/httpbin/range/") {
			handleRange(w, r)
			return
		}

		if strings.HasPrefix(r.RequestLine.RequestTarget, "/video") {
			handleVideo(w, r)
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

	resp, err := http.Get(fmt.Sprintf("%s/stream/%s", httpBinHost, countStr))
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

func handleRange(w *response.Writer, r *request.Request) {
	rngVal := strings.TrimPrefix(r.RequestLine.RequestTarget, "/httpbin/range/")
	resp, err := http.Get(fmt.Sprintf("%s/range/%s", httpBinHost, rngVal))
	if err != nil {
		fmt.Println("error getting from httpbin:", err)
	}
	defer resp.Body.Close()

	w.WriteStatusLine(200)

	h := headers.New()
	h.Set("Content-Type", "text/plain")
	h.Set("Transfer-Encoding", "chunked")
	h.Set("Connection", "close")
	h.Set("Trailer", "X-Content-Length, X-Content-SHA256")
	w.WriteHeaders(h)

	buf := make([]byte, 32)
	content := make([]byte, 0)

	for {
		n, err := resp.Body.Read(buf)
		if n > 0 {
			_, err := w.WriteChunkedBody(buf[:n])
			if err != nil {
				fmt.Println("write error:", err)
			}
			content = append(content, buf[:n]...)
		}

		if err == io.EOF {
			break
		}

		if err != nil {
			fmt.Println("read error:", err)
		}
	}

	w.WriteChunkedBodyDone()

	hash := sha256.Sum256(content)

	trailers := headers.New()
	trailers.Set("X-Content-SHA256", hex.EncodeToString(hash[:]))
	trailers.Set("X-Content-Length", strconv.Itoa(len(content)))

	err = w.WriteTrailers(trailers)
	if err != nil {
		fmt.Println("error writing trailers:", err)
	}
}

func handleVideo(w *response.Writer, r *request.Request) {
	h := headers.New()
	h.Set("Content-Type", "video/mp4")
	h.Set("Connection", "close")

	file, err := os.Open("assets/vim.mp4")
	if err != nil {
		fmt.Println("error opening file:", err)
		return
	}
	defer file.Close()

	info, err := file.Stat()
	if err != nil {
		fmt.Println("error obtaining file info:", err)
		return
	}

	fileSize := info.Size()
	h.Set("Content-Length", strconv.FormatInt(fileSize, 10))

	if err := w.WriteStatusLine(200); err != nil {
		fmt.Println("error writing status line:", err)
		return
	}

	if err = w.WriteHeaders(h); err != nil {
		fmt.Println("error writing headers:", err)
		return
	}

	buf := make([]byte, 32)

	for {
		n, err := file.Read(buf)
		if n > 0 {
			if _, err := w.WriteBody(buf[:n]); err != nil {
				fmt.Println("error writing body:", err)
				return
			}
		}

		if err == io.EOF {
			break
		}

		if err != nil {
			fmt.Println("read error:", err)
			break
		}
	}
}
