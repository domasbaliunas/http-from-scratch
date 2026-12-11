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

		parts := strings.Split(strings.Trim(requestLine, "\r\n"), " ")
		method := parts[0]
		uri := parts[1]
		version := parts[2]

		fmt.Println(method, uri, version)
		fmt.Println()

		var headers map[string]string = make(map[string]string)

		for {
			fieldLine, err := reader.ReadString('\n')

			if err != nil {
				fmt.Println("Failed to read field line:", err)
				break
			}

			if fieldLine == "\r\n" {
				break
			}

			parts := strings.Split(strings.Trim(fieldLine, "\r\n"), ":")
			fieldName := strings.Trim(parts[0], " \v")
			fieldValue := strings.Trim(parts[1], " \v")

			headers[fieldName] = fieldValue
			fmt.Println(fieldName + ": " + fieldValue)
		}

		fmt.Println()

		connection.Close()
	}

	listener.Close()
}
