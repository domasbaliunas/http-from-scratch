package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"net"
	"strings"
)

const OWS = " \t"
const CRLF = "\r\n"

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

		requestLine, err := ParseRequestLine(reader)

		if err == io.EOF {
			continue
		}

		if err != nil {
			fmt.Println("Failed to read request line:", err)
			break
		}

		fmt.Println(requestLine.method, requestLine.uri, requestLine.version)
		fmt.Println()

		var headers map[string]string = make(map[string]string)

		for {
			fieldName, fieldValue, done, err := ParseFieldLine(reader)

			if err != nil {
				fmt.Println("Failed to read field line:", err)
				break
			}

			if done {
				break
			}

			headers[fieldName] = fieldValue

			fmt.Println(fieldName + ": " + fieldValue)
		}

		fmt.Println()

		if requestLine.version == "HTTP/1.1" {
			if requestLine.method == "GET" {
				connection.Write([]byte("HTTP/1.1 200" + CRLF + CRLF))
			} else {
				connection.Write([]byte("HTTP/1.1 405" + CRLF + CRLF))
			}
		} else {
			connection.Write([]byte("HTTP/1.1 505" + CRLF + CRLF))
		}

		connection.Close()
	}

	listener.Close()
}

type RequestLine struct {
	method, uri, version string
}

func ParseRequestLine(reader *bufio.Reader) (*RequestLine, error) {
	line, err := reader.ReadString('\n')

	if err != nil {
		return nil, err
	}

	parts := strings.Split(strings.TrimSuffix(line, CRLF), " ")

	if len(parts) != 3 {
		return nil, errors.New("malformed request line")
	}

	requestLine := RequestLine{}
	requestLine.method = parts[0]
	requestLine.uri = parts[1]
	requestLine.version = parts[2]

	return &requestLine, nil
}

func ParseFieldLine(reader *bufio.Reader) (name, value string, done bool, err error) {
	line, err := reader.ReadString('\n')

	if err != nil {
		return "", "", false, err
	}

	line = strings.TrimSuffix(line, CRLF)

	if line == "" {
		return "", "", true, nil
	}

	name, value, ok := strings.Cut(line, ":")

	if !ok || name == "" || strings.ContainsAny(name, OWS) {
		return "", "", false, errors.New("malformed field line")
	}

	return strings.ToLower(name), strings.Trim(value, OWS), false, nil
}
