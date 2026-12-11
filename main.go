package main

import (
	"bufio"
	"fmt"
	"net"
	"strings"
)

func main() {
	listener, err := net.Listen("tcp", ":8080")

	if err != nil {
		fmt.Println("Failed to create a TCP listener:", err)
		return
	}

	for {
		connection, err := listener.Accept()

		if err != nil {
			fmt.Println("TCP connection failure:", err)
			break
		}

		reader := bufio.NewReader(connection)

		requestLine, err := reader.ReadString('\n')

		if err != nil {
			fmt.Println("Failed to read request line:", err)
			break
		}

		requestLineParts := strings.Split(strings.Trim(requestLine, "\r\n"), " ")
		method := requestLineParts[0]
		uri := requestLineParts[1]
		version := requestLineParts[2]

		fmt.Println(method, []byte(method))
		fmt.Println(uri, []byte(uri))
		fmt.Println(version, []byte(version))
		fmt.Println()

		connection.Close()
	}

	listener.Close()
}
