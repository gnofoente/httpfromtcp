package headers

import (
	"bytes"
	"fmt"
	"regexp"
	"strings"
)

type Headers map[string]string

const crlf = "\r\n"

func New() Headers {
	return make(Headers)
}

func (h Headers) Parse(data []byte) (n int, done bool, err error) {
	index := bytes.Index(data, []byte(crlf))
	if index == -1 {
		return 0, false, nil
	}

	if index == 0 {
		return 2, true, nil
	}

	raw, _, _ := strings.Cut(string(data), crlf)
	name, value, found := strings.Cut(raw, ":")
	if !found {
		return 0, false, fmt.Errorf("invalid field-line")
	}

	if strings.ContainsAny(name, " ") {
		return 0, false, fmt.Errorf("invalid field-line")
	}

	match, err := regexp.Match(`^[a-zA-Z0-9!#$%&'*+\-._|~^]+$`, []byte(name))
	if !match || err != nil {
		return 0, false, fmt.Errorf("invalid field-line")
	}

	name = strings.ToLower(name)

	value = strings.Trim(value, " ")
	h.Set(name, value)
	return index + 2, false, nil
}

func (h Headers) Get(key string) string {
	return h[strings.ToLower(key)]
}

func (h Headers) Set(key, value string) {
	if v, ok := h[key]; ok {
		h[key] = v + fmt.Sprintf(", %s", value)
		return
	}

	h[key] = value
}
