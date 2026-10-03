package response

import (
	"fmt"
	"httpfromtcp/internal/headers"
	"net"
)

type Writer struct {
	connection net.Conn
}

func NewWriter(c net.Conn) *Writer {
	return &Writer{connection: c}
}

func (w *Writer) WriteStatusLine(statusCode StatusCode) error {
	rp, _ := codeToReasonPhrase[statusCode]
	_, err := w.connection.Write(fmt.Appendf(nil, "HTTP/1.1 %d %s\r\n", statusCode, rp))
	return err
}

func (w *Writer) WriteHeaders(headers headers.Headers) error {
	var bytes []byte

	for header, value := range headers {
		bytes = append(bytes, fmt.Appendf(nil, "%s: %s\r\n", header, value)...)
	}

	bytes = append(bytes, []byte("\r\n")...)

	_, err := w.connection.Write(bytes)
	return err
}

func (w *Writer) WriteBody(p []byte) (int, error) {
	return w.connection.Write(p)
}
