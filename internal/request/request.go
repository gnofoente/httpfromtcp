package request

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"

	"httpfromtcp/internal/headers"
)

type ParserStatus int

const (
	Initialized ParserStatus = iota
	ParsingHeaders
	ParsingBody
	Done
)

type Request struct {
	RequestLine  *RequestLine
	ParserStatus ParserStatus
	Headers      headers.Headers
	Body         []byte
}

type RequestLine struct {
	HttpVersion   string
	RequestTarget string
	Method        string
}

const crlf = "\r\n"
const bufferSize = 8

var methods = []string{
	"GET",
	"POST",
	"PUT",
	"PATCH",
	"DELETE",
	"OPTIONS",
}

func RequestFromReader(reader io.Reader) (*Request, error) {
	request := &Request{ParserStatus: Initialized}
	buf := make([]byte, bufferSize)
	totalBytesRead := 0

	for request.ParserStatus != Done {
		bytesParsed, err := request.parse(buf[:totalBytesRead])
		if err != nil {
			return nil, err
		}

		copy(buf, buf[bytesParsed:])
		totalBytesRead -= bytesParsed

		if request.ParserStatus == Done {
			break
		}

		if bytesParsed > 0 {
			continue
		}

		full := totalBytesRead >= len(buf)
		if full {
			grow(&buf)
		}

		bytesRead, err := reader.Read(buf[totalBytesRead:])
		if err != nil {
			if errors.Is(err, io.EOF) {
				request.ParserStatus = Done
				if len(request.Body) < cap(request.Body) {
					return nil, fmt.Errorf("body shorter than content length")
				}
				break
			}
			return nil, err
		}

		totalBytesRead += bytesRead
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
		r.Headers = headers.New()
		r.ParserStatus = ParsingHeaders
		return n, nil
	case ParsingHeaders:
		n, done, err := r.Headers.Parse(data)
		if err != nil {
			return n, err
		}
		if done {
			contentLengthStr := r.Headers.Get("Content-Length")
			if contentLengthStr == "" {
				r.ParserStatus = Done
				return n, nil
			}
			r.ParserStatus = ParsingBody
		}
		return n, err
	case ParsingBody:
		contentLength, err := strconv.Atoi(r.Headers.Get("Content-Length"))
		if err != nil {
			return 0, err
		}

		if r.Body == nil {
			r.Body = make([]byte, 0, contentLength)
		}

		r.Body = append(r.Body, data...)

		if len(r.Body) > contentLength {
			return 0, err
		}

		if len(r.Body) == contentLength {
			r.ParserStatus = Done
		}

		return len(data), nil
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

	if !slices.Contains(methods, parts[0]) {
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
