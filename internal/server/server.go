package server

import (
	"fmt"
	"http-from-scratch/internal/request"
	"http-from-scratch/internal/response"
	"net"
)

type Server struct {
	listener net.Listener
	handler  Handler
	closed   bool
}

func Serve(port uint16, handler Handler) (*Server, error) {
	listener, err := net.Listen("tcp", fmt.Sprintf(":%d", port))
	if err != nil {
		return nil, err
	}

	server := &Server{
		listener: listener,
		handler:  handler,
		closed:   false,
	}

	go server.listen()

	return server, nil
}

func (s *Server) Close() error {
	s.closed = true
	err := s.listener.Close()
	if err != nil {
		return err
	}
	return nil
}

func (s *Server) listen() {
	for {
		conn, err := s.listener.Accept()
		if err != nil {
			if s.closed {
				return
			}
			fmt.Printf("Error accepting connection: %v", err)
			continue
		}

		go s.handle(conn)
	}
}

func (s *Server) handle(conn net.Conn) {
	defer conn.Close()

	responseWriter := response.NewWriter(conn)
	headers := response.GetDefaultHeaders(0)
	request, err := request.RequestFromReader(conn)
	if err != nil {
		responseWriter.WriteStatusLine(response.BadRequest)
		responseWriter.WriteHeaders(*headers)
		return
	}

	s.handler(responseWriter, request)
}
