package request

import (
	"fmt"
	"io"
	"strings"
)

type ParserStatus int

const (
	Initialized ParserStatus = iota
	Done
)

type Request struct {
	RequestLine  RequestLine
	ParserStatus ParserStatus
}

type RequestLine struct {
	HttpVersion   string
	RequestTarget string
	Method        string
}

const crlf = "\r\n"
const bufferSize = 8

func RequestFromReader(reader io.Reader) (*Request, error) {
	/*
		What is {reader}?
		- The http request that I want to parse and convert to a struct.

		What am I supposed to do?
		- Call its Read() method to grab the bytes coming,
		  then glue them together until I find a line.
		  Once I find a line, I will try to parse the line.

		What "parse the line" means?
		- It means searching for the text patterns and extracting
		  them into relevant information inside the "Request" struct.
	*/
	buf := make([]byte, 8, 8)
	var readerError error
	var copied, read, totalRead int
	var line *RequestLine

	for readerError == nil {
		full := buf[len(buf)-1] != 0

		if full {
			l := len(buf) * 2
			newbuf := make([]byte, l, l)
			copied = copy(newbuf, buf)
			buf = newbuf
		}

		if full {
			read, readerError = reader.Read(buf[copied:])
		} else {
			read, readerError = reader.Read(buf[totalRead:])
		}

		totalRead += read

		if readerError != nil {
			if readerError == io.EOF {
				break
			}

			return nil, fmt.Errorf("failed to read bytes from reader: %w", readerError)
		}

		var err error
		_, line, err = parseRequestLine(string(buf))
		if err != nil {
			return nil, fmt.Errorf("failed to parse: %w", err)
		}
	}

	if line == nil {
		return nil, fmt.Errorf("invalid request")
	}

	return &Request{RequestLine: *line}, nil
}

func parseRequestLine(str string) (int, *RequestLine, error) {
	parts := strings.Split(str, crlf)
	if len(parts) < 2 {
		return 0, nil, nil
	}

	requestLine := parts[0]
	content := strings.Split(requestLine, " ")

	if len(content) != 3 {
		return 0, nil, fmt.Errorf("invalid request line")
	}

	method := content[0]
	if method != strings.ToUpper(method) {
		return 0, nil, fmt.Errorf("invalid method: %s must be uppercase", method)
	}

	version := strings.Split(content[2], "/")
	versionNumber := version[1]
	if versionNumber != "1.1" {
		return 0, nil, fmt.Errorf("invalid HTTP version (%s): supported version is 1.1", versionNumber)
	}

	return len(requestLine), &RequestLine{
		Method:        method,
		RequestTarget: content[1],
		HttpVersion:   versionNumber,
	}, nil
}
