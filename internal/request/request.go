package request

import (
	"errors"
	"http-from-scratch/internal/headers"
	"io"
	"strconv"
	"strings"
)

type parserState string

const (
	StateInit    parserState = "init"
	StateHeaders parserState = "headers"
	StateBody    parserState = "body"
	StateDone    parserState = "done"
	StateError   parserState = "error"
)

type Request struct {
	RequestLine RequestLine
	Headers     *headers.Headers
	Body        []byte
	parserState parserState
}

type RequestLine struct {
	Method        string
	RequestTarget string
	HttpVersion   string
}

func newRequest() *Request {
	return &Request{
		parserState: StateInit,
		Headers:     headers.NewHeaders(),
	}
}

func RequestFromReader(reader io.Reader) (*Request, error) {

	request := newRequest()

	buff := make([]byte, 1024)
	buffLen := 0
	for request.parserState != StateDone && request.parserState != StateError {
		n, err := reader.Read(buff[buffLen:])
		if err != nil {
			return nil, err
		}
		buffLen += n

		consumed, err := request.parse(buff[:buffLen])
		if err != nil {
			return nil, err
		}

		copy(buff, buff[consumed:buffLen])

		buffLen -= consumed

	}

	return request, nil
}

func getInt(headers *headers.Headers, name string, defaultValue int) int {
	value, exists := headers.Get(name)
	if !exists {
		return defaultValue
	}

	integer, err := strconv.Atoi(value)
	if err != nil {
		return defaultValue
	}

	return integer
}

func (r *Request) parse(data []byte) (int, error) {
	read := 0

outer:
	for {
		currentData := data[read:]

		switch r.parserState {
		case StateError:
			return 0, errors.New("Error parsing request")

		case StateInit:
			requestline, n, err := parseRequestLine(string(currentData))
			if err != nil {
				r.parserState = StateError
				return 0, err
			}
			if n == 0 {
				break outer
			}

			r.RequestLine = *requestline
			read += n
			r.parserState = StateHeaders

		case StateHeaders:
			n, done, err := r.Headers.Parse(currentData)
			if err != nil {
				r.parserState = StateError
				return 0, err
			}

			if n == 0 {
				break outer
			}

			read += n

			if done {
				r.parserState = StateBody
			}

		case StateBody:

			length := getInt(r.Headers, "content-length", 0)

			if length == 0 {
				r.parserState = StateDone
				return 0, nil
			}

			if len(currentData) < length {
				break outer
			}
			r.Body = append(r.Body, currentData...)
			if len(r.Body) > length {
				r.parserState = StateDone
				return len(r.Body), errors.New("Content length is greater than specified")
			}

			if len(r.Body) == length {
				r.parserState = StateDone
				return len(r.Body), nil
			}

			read += len(r.Body)

		case StateDone:
			break outer

		default:
			panic("State machine error")
		}
	}

	return read, nil
}

func parseRequestLine(input string) (*RequestLine, int, error) {
	separator := "\r\n"
	separatorIndex := strings.Index(input, separator)

	if separatorIndex == -1 {
		return nil, 0, nil
	}

	read := separatorIndex + len(separator)

	t := strings.Split(input, "\r\n")[0]

	parts := strings.Split(t, " ")

	if len(parts) != 3 {
		return nil, 0, errors.New("Invalid number of parts in request line")
	}

	method := parts[0]
	requestTarget := parts[1]
	httpVersion := strings.Split(parts[2], "/")[1]

	if method != strings.ToUpper(method) {
		return nil, 0, errors.New("Invalid method Request line")
	}

	if httpVersion != "1.1" {
		return nil, 0, errors.New("Invalid version in Request line")
	}

	requestline := &RequestLine{
		Method:        method,
		RequestTarget: requestTarget,
		HttpVersion:   httpVersion,
	}

	return requestline, read, nil
}
