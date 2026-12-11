package main

import (
	"fmt"
	"net"
)

func main() {
	listener, err := net.Listen("tcp", ":8080")

	if err != nil {
		fmt.Println("Failed to create a TCP listener:", err)
		return
	}

	connection, err := listener.Accept()

	if err != nil {
		fmt.Println("TCP connection failure:", err)
	}

	connection.Close()

	listener.Close()
}
