package response

import (
	"fmt"
	"httpfromtcp/internal/headers"
	"net"
)

type state int

const (
	stateStatusLine state = iota
	stateHeaders
	stateBody
)

type Writer struct {
	state      state
	connection net.Conn
}

func NewWriter(c net.Conn) *Writer {
	return &Writer{
		connection: c,
		state:      stateStatusLine,
	}
}

func (w *Writer) WriteStatusLine(statusCode StatusCode) error {
	if w.state != stateStatusLine {
		return fmt.Errorf("cannot write status line in state %d", w.state)
	}

	rp, _ := codeToReasonPhrase[statusCode]
	_, err := w.connection.Write(fmt.Appendf(nil, "HTTP/1.1 %d %s\r\n", statusCode, rp))
	if err == nil {
		w.state = stateHeaders
	}
	return err
}

func (w *Writer) WriteHeaders(headers headers.Headers) error {
	if w.state != stateHeaders {
		return fmt.Errorf("cannot write headers in state %d", w.state)
	}

	var bytes []byte

	for header, value := range headers {
		bytes = append(bytes, fmt.Appendf(nil, "%s: %s\r\n", header, value)...)
	}

	bytes = append(bytes, []byte("\r\n")...)

	_, err := w.connection.Write(bytes)
	if err == nil {
		w.state = stateBody
	}
	return err
}

func (w *Writer) WriteBody(p []byte) (int, error) {
	if w.state != stateBody {
		return 0, fmt.Errorf("cannot write body in state %d", w.state)
	}
	return w.connection.Write(p)
}

func (w *Writer) WriteChunkedBody(p []byte) (int, error) {
	if w.state != stateBody {
		return 0, fmt.Errorf("cannot write body in state %d", w.state)
	}

	hexSize := fmt.Sprintf("%X", len(p))
	bytes := fmt.Appendf(nil, "%s\r\n%s\r\n", hexSize, p)
	return w.connection.Write(bytes)
}

func (w *Writer) WriteChunkedBodyDone() (int, error) {
	if w.state != stateBody {
		return 0, fmt.Errorf("cannot write body in state %d", w.state)
	}
	return w.connection.Write(fmt.Appendf(nil, "0\r\n"))
}

func (w *Writer) WriteTrailers(h headers.Headers) error {
	if w.state != stateBody {
		return fmt.Errorf("cannot write trailers in state %d", w.state)
	}

	var data []byte

	for header, value := range h {
		data = fmt.Appendf(data, "%s: %s\r\n", header, value)
	}

	data = fmt.Appendf(data, "\r\n")

	_, err := w.connection.Write(data)
	return err
}
