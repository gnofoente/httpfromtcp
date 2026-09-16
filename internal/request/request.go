package request

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"strings"

	"httpfromtcp/internal/headers"
)

type ParserStatus int

const (
	Initialized ParserStatus = iota
	ParsingHeaders
	Done
)

type Request struct {
	RequestLine  *RequestLine
	ParserStatus ParserStatus
	Headers      headers.Headers
}

type RequestLine struct {
	HttpVersion   string
	RequestTarget string
	Method        string
}

const crlf = "\r\n"
const bufferSize = 8

func RequestFromReader(reader io.Reader) (*Request, error) {
	request := &Request{ParserStatus: Initialized}
	buf := make([]byte, bufferSize)
	totalBytesRead := 0

	for request.ParserStatus != Done {
		full := totalBytesRead >= len(buf)

		if full {
			grow(&buf)
		}

		bytesRead, err := reader.Read(buf[totalBytesRead:])
		if err != nil {
			if errors.Is(err, io.EOF) {
				request.ParserStatus = Done
				break
			}
			return nil, err
		}

		totalBytesRead += bytesRead

		bytesParsed, err := request.parse(buf[:totalBytesRead])
		if err != nil {
			return nil, err
		}

		copy(buf, buf[bytesParsed:])
		totalBytesRead -= bytesParsed
	}

	if request.RequestLine == nil {
		return nil, fmt.Errorf("invalid request")
	}

	return request, nil
}

func (r *Request) parse(data []byte) (int, error) {
	switch r.ParserStatus {
	case Initialized:
		n, requestLine, err := parseRequestLine(data)
		if err != nil {
			return 0, err
		}
		if n == 0 {
			return 0, nil
		}
		r.RequestLine = requestLine
		r.ParserStatus = ParsingHeaders
		r.Headers = headers.New()
		return n, nil
	case ParsingHeaders:
		n, done, err := r.Headers.Parse(data)
		if err != nil {
			return 0, err
		}
		if done {
			r.ParserStatus = Done
		}
		return n, err
	case Done:
		return 0, fmt.Errorf("error: trying to read in a done state")
	default:
		return 0, fmt.Errorf("that's bananas")
	}
}

func grow(buf *[]byte) int {
	l := len(*buf) * 2
	newbuf := make([]byte, l, l)
	copied := copy(newbuf, *buf)
	*buf = newbuf
	return copied
}

func parseRequestLine(data []byte) (int, *RequestLine, error) {
	index := bytes.Index(data, []byte(crlf))
	if index == -1 {
		return 0, nil, nil
	}

	requestLineText := string(data[:index])
	requestLine, err := requestLineFromString(requestLineText)
	if err != nil {
		return 0, nil, err
	}

	return index + 2, requestLine, nil
}

func requestLineFromString(s string) (*RequestLine, error) {
	parts := strings.Split(s, " ")
	if len(parts) != 3 {
		return nil, fmt.Errorf("invalid request line: %s", parts)
	}

	if parts[0] != "GET" {
		return nil, fmt.Errorf("invalid method")
	}

	protocolAndVersion := strings.Split(parts[2], "/")
	if len(protocolAndVersion) != 2 {
		return nil, fmt.Errorf("invalid request line: %s", protocolAndVersion)
	}

	p := protocolAndVersion[0]
	if p != "HTTP" {
		return nil, fmt.Errorf("invalid protocol: %s", p)
	}

	v := protocolAndVersion[1]
	if v != "1.1" {
		return nil, fmt.Errorf("invalid HTTP version: %s", v)
	}

	return &RequestLine{
		Method:        parts[0],
		RequestTarget: parts[1],
		HttpVersion:   v,
	}, nil
}
