package response

import (
	"fmt"
	"http-from-scratch/internal/headers"
	"io"
	"strconv"
)

type StatusCode uint16

const (
	OK          StatusCode = 200
	BadRequest  StatusCode = 400
	ServerError StatusCode = 500
)

func GetDefaultHeaders(contentLen int) *headers.Headers {
	headers := headers.NewHeaders()

	headers.Set("Content-Length", strconv.Itoa(contentLen))
	headers.Set("Connection", "close")
	headers.Set("Content-Type", "text/plain")

	return headers
}

type Writer struct {
	writer io.Writer
}

func NewWriter(writer io.Writer) *Writer {
	return &Writer{
		writer: writer,
	}
}

func (w *Writer) WriteStatusLine(statusCode StatusCode) error {
	var msg string
	switch statusCode {
	case OK:
		msg = "HTTP/1.1 200 OK\r\n"
	case BadRequest:
		msg = "HTTP/1.1 400 Bad Request\r\n"
	case ServerError:
		msg = "HTTP/1.1 500 Internal Server Error\r\n"
	}

	_, err := w.writer.Write([]byte(msg))

	return err
}

func (w *Writer) WriteHeaders(headers headers.Headers) error {
	var err error = nil
	b := []byte{}
	headers.ForEach(func(name, value string) {
		if err != nil {
			return
		}
		b = fmt.Appendf(b, "%s: %s\r\n", name, value)
	})
	b = fmt.Append(b, "\r\n")

	_, err = w.writer.Write(b)

	return err
}

func (w *Writer) WriteBody(p []byte) (int, error) {
	n, err := w.writer.Write(p)

	return n, err
}

func (w *Writer) WriteChunkedBody(p []byte) (int, error) {
	hex := fmt.Sprintf("%X", len(p))
	body := fmt.Sprintf("%s\r\n%s\r\n", hex, string(p))

	n, err := w.writer.Write([]byte(body))

	return n, err
}
func (w *Writer) WriteChunkedBodyDone() (int, error) {
	body := []byte("0\r\n")

	n, err := w.writer.Write(body)
	return n, err
}

func (w *Writer) WriteTrailers(h headers.Headers) error {
	var err error = nil
	b := []byte{}
	h.ForEach(func(name, value string) {
		if err != nil {
			return
		}
		b = fmt.Appendf(b, "%s: %s\r\n", name, value)
	})
	b = fmt.Append(b, "\r\n")

	_, err = w.writer.Write(b)

	return err
}
