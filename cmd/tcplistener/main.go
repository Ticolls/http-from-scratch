package main

import (
	"fmt"
	"http-from-scratch/internal/request"
	"log"
	"net"
)

func main() {

	listener, err := net.Listen("tcp", ":42069")
	if err != nil {
		log.Fatal("erro escutando porta: " + err.Error())
	}

	defer listener.Close()

	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Fatal("erro estabelecendo conexão: " + err.Error())
			break
		}

		request, err := request.RequestFromReader(conn)

		if err != nil {
			log.Fatal("erro lendo da conexão: " + err.Error())
			break
		}

		fmt.Println("Request line:")
		fmt.Printf("- Method: %s\n", request.RequestLine.Method)
		fmt.Printf("- Target: %s\n", request.RequestLine.RequestTarget)
		fmt.Printf("- Version: %s\n", request.RequestLine.HttpVersion)

		fmt.Println("Headers:")
		request.Headers.ForEach(func(name, value string) {
			fmt.Printf("- %s: %s\n", name, value)
		})

		fmt.Println("Body:")
		fmt.Printf("%s\n", string(request.Body))
	}

}
