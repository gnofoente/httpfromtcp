package request

import (
	"fmt"
	"io"
	"strings"
)

type Request struct {
	RequestLine RequestLine
}

type RequestLine struct {
	HttpVersion   string
	RequestTarget string
	Method        string
}

func RequestFromReader(reader io.Reader) (*Request, error) {
	bytes, err := io.ReadAll(reader)
	if err != nil {
		return nil, err
	}

	requestLine, err := parseRequestLine(string(bytes))
	if err != nil {
		return nil, err
	}

	return &Request{*requestLine}, nil
}

func parseRequestLine(str string) (*RequestLine, error) {
	if strings.Index(str, "\r\n") == -1 {
		return nil, fmt.Errorf("invalid request line")
	}

	parts := strings.Split(str, "\r\n")
	requestLine := parts[0]
	content := strings.Split(requestLine, " ")

	if len(content) != 3 {
		return nil, fmt.Errorf("invalid request line")
	}

	method := content[0]
	if method != strings.ToUpper(method) {
		return nil, fmt.Errorf("invalid method: %s must be uppercase", method)
	}

	version := strings.Split(content[2], "/")
	versionNumber := version[1]
	if versionNumber != "1.1" {
		return nil, fmt.Errorf("invalid HTTP version (%s): supported version is 1.1", versionNumber)
	}

	return &RequestLine{
		Method:        method,
		RequestTarget: content[1],
		HttpVersion:   versionNumber,
	}, nil
}
