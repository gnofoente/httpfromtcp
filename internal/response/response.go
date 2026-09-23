package response

import (
	"fmt"
	"httpfromtcp/internal/headers"
	"io"
	"strconv"
)

type StatusCode int

const (
	Ok                  StatusCode = 200
	BadRequest          StatusCode = 400
	InternalServerError StatusCode = 500
	connectionClose     string     = "close"
	contentTypeTextData string     = "text/plain"
)

var codeToReasonPhrase = map[StatusCode]string{
	Ok:                  "OK",
	BadRequest:          "Bad Request",
	InternalServerError: "Internal Server Error",
}

func WriteStatusLine(w io.Writer, statusCode StatusCode) error {
	rp, _ := codeToReasonPhrase[statusCode]
	_, err := w.Write(fmt.Appendf(nil, "HTTP/1.1 %d %s\r\n", statusCode, rp))
	return err
}

func WriteHeaders(w io.Writer, headers headers.Headers) error {
	var bytes []byte

	for header, value := range headers {
		bytes = append(bytes, fmt.Appendf(nil, "%s: %s\r\n", header, value)...)
	}

	bytes = append(bytes, []byte("\r\n")...)

	_, err := w.Write(bytes)
	return err
}

func GetDefaultHeaders(contentLen int) headers.Headers {
	h := headers.New()
	h.Set("Content-Length", strconv.Itoa(contentLen))
	h.Set("Connection", connectionClose)
	h.Set("Content-Type", contentTypeTextData)
	return h
}
