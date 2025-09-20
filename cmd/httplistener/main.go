package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"http-from-scratch/internal/headers"
	"http-from-scratch/internal/request"
	"http-from-scratch/internal/response"
	"http-from-scratch/internal/server"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
)

const port = 42069

func respond200() []byte {
	return []byte(`
		<html>
			<head>
				<title>200 OK</title>
			</head>
			<body>
				<h1>Success!</h1>
				<p>Your request was an absolute banger.</p>
			</body>
		</html>
	`)
}

func respond400() []byte {
	return []byte(`
		<html>
			<head>
				<title>400 Bad Request</title>
			</head>
			<body>
				<h1>Bad Request</h1>
				<p>Your request honestly kinda sucked.</p>
			</body>
		</html>
	`)
}

func respond500() []byte {
	return []byte(`
		<html>
			<head>
				<title>500 Internal Server Error</title>
			</head>
			<body>
				<h1>Internal Server Error</h1>
				<p>Okay, you know what? This one is on me.</p>
			</body>
		</html>
	`)
}

func handler(w *response.Writer, req *request.Request) {
	h := response.GetDefaultHeaders(0)
	b := respond200()
	statusCode := response.OK

outer:
	switch {
	case req.RequestLine.RequestTarget == "/yourproblem":
		statusCode = response.BadRequest
		b = respond400()
	case req.RequestLine.RequestTarget == "/myproblem":
		statusCode = response.ServerError
		b = respond500()
	case req.RequestLine.RequestTarget == "/video":
		file, err := os.ReadFile("assets/vim.mp4")
		if err != nil {
			statusCode = response.ServerError
			b = respond500()
			break outer
		}
		h.Replace("Content-Type", "video/mp4")
		h.Replace("Content-Length", fmt.Sprintf("%d", len(file)))

		w.WriteStatusLine(response.OK)
		w.WriteHeaders(*h)
		w.WriteBody(file)

	case strings.HasPrefix(req.RequestLine.RequestTarget, "/httpbin/stream/"):
		str := strings.TrimPrefix(req.RequestLine.RequestTarget, "/httpbin/stream/")
		size, err := strconv.Atoi(str)
		if err != nil {
			statusCode = response.BadRequest
			b = respond400()
			break outer
		}

		resp, err := http.Get(fmt.Sprintf("https://httpbin.org/stream/%d", size))
		if err != nil {
			statusCode = response.ServerError
			b = respond500()
			break outer
		}

		trailers := headers.NewHeaders()

		w.WriteStatusLine(statusCode)
		h.Remove("Content-Length")
		h.Set("Transfer-Encoding", "chunked")
		h.Replace("Content-Type", "text/plain")
		h.Set("Trailer", "X-Content-SHA256")
		h.Set("Trailer", "X-Content-Length")
		w.WriteHeaders(*h)

		body := []byte{}
		length := 0
		for {
			data := make([]byte, 1024)
			n, err := resp.Body.Read(data)
			if err != nil {
				break
			}

			w.WriteChunkedBody(data[:n])
			body = append(body, data[:n]...)
			length += n
		}

		sum := sha256.Sum256(body)
		hashStr := hex.EncodeToString(sum[:])

		trailers.Set("X-Content-SHA256", hashStr)
		trailers.Set("X-Content-Length", fmt.Sprintf("%d", length))

		w.WriteChunkedBodyDone()
		w.WriteHeaders(*trailers)
		return
	}

	w.WriteStatusLine(statusCode)
	h.Replace("Content-Length", fmt.Sprintf("%d", len(b)))
	h.Replace("Content-Type", "text/html")
	w.WriteHeaders(*h)
	w.WriteBody(b)
}

func main() {
	server, err := server.Serve(port, handler)
	if err != nil {
		log.Fatalf("Error starting server: %v", err)
	}
	defer server.Close()
	log.Println("Server started on port", port)

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan
	log.Println("Server gracefully stopped")
}
