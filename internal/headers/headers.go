package headers

import (
	"bytes"
	"errors"
	"fmt"
	"regexp"
	"strings"
)

type Headers struct {
	headers map[string]string
}

func NewHeaders() *Headers {
	return &Headers{
		headers: map[string]string{},
	}
}

func (h *Headers) ForEach(f func(string, string)) {
	for k, v := range h.headers {
		f(k, v)
	}
}

func (h *Headers) Get(name string) (string, bool) {
	str, ok := h.headers[strings.ToLower(name)]
	return str, ok
}

func (h *Headers) Set(name, value string) {
	name = strings.ToLower(name)

	if v, ok := h.headers[name]; ok == true {
		h.headers[name] = fmt.Sprintf("%s,%s", v, value)
		return
	}
	h.headers[name] = value
}

func (h *Headers) Replace(name, value string) {
	name = strings.ToLower(name)

	h.headers[name] = value
}

func (h *Headers) Remove(name string) {
	name = strings.ToLower(name)

	delete(h.headers, name)
}

var crlf = []byte("\r\n")

var fieldNameRE = regexp.MustCompile(`^[A-Za-z0-9!#$%&'*+\-.\^_` + "`" + `|~]+$`)

func isValidFieldName(s string) bool {
	return fieldNameRE.MatchString(s)
}

func parseHeader(data []byte) (string, string, error) {
	separator := []byte(":")
	parts := bytes.SplitN(data, separator, 2)
	if len(parts) != 2 {
		return "", "", errors.New("Malformed header")
	}

	if strings.HasSuffix(string(parts[0]), " ") {
		return "", "", errors.New("malformed field name")
	}

	name := strings.ToLower(string(bytes.TrimSpace(parts[0])))
	value := strings.ToLower(string(bytes.TrimSpace(parts[1])))

	if len(name) < 1 || !isValidFieldName(name) {
		return "", "", errors.New("malformed field name")
	}

	return name, value, nil
}

func (h Headers) Parse(data []byte) (int, bool, error) {

	done := false
	read := 0
	for {
		crlfIndex := bytes.Index(data[read:], crlf)
		if crlfIndex == -1 {
			break
		}

		if crlfIndex == 0 {
			done = true
			read += len(crlf)
			break
		}

		name, value, err := parseHeader(data[read : read+crlfIndex])
		if err != nil {
			return 0, false, err
		}

		read += crlfIndex + len(crlf)
		h.Set(name, value)
	}

	return read, done, nil
}
