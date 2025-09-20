package server

import (
	"fmt"
	"http-from-scratch/internal/request"
	"http-from-scratch/internal/response"
	"io"
)

type HandlerError struct {
	statusCode response.StatusCode
	msg        string
}

func NewHandlerError(statusCode response.StatusCode, msg string) *HandlerError {
	return &HandlerError{
		statusCode: statusCode,
		msg:        msg,
	}
}

type Handler func(w *response.Writer, req *request.Request)

func WriteHandlerError(w io.Writer, handlerError *HandlerError) error {
	text := fmt.Sprintf("%d: %s", handlerError.statusCode, handlerError.msg)
	_, err := w.Write([]byte(text))
	return err
}
