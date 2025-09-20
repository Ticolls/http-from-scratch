package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"os"
)

func main() {
	addr, err := net.ResolveUDPAddr("udp", ":42069")
	if err != nil {
		log.Fatal("erro resolvendo addr: " + err.Error())
	}

	conn, err := net.DialUDP("udp", nil, addr)
	if err != nil {
		log.Fatal("erro resolvendo addr: " + err.Error())
	}
	defer conn.Close()

	bufioReader := bufio.NewReader(os.Stdin)

	for {
		fmt.Println("> ")

		delim := byte('\n')

		str, err := bufioReader.ReadString(delim)

		if err != nil {
			fmt.Println("Erro lendo string: " + err.Error())
		}

		_, err = conn.Write([]byte(str))
		if err != nil {
			fmt.Println("Erro enviando string: " + err.Error())
		}
	}
}
