package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"mime"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

const OWS = " \t"
const CRLF = "\r\n"
const SERVE_DIR = "www"
const READ_TIMEOUT = time.Second * 30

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
			continue
		}

		if errors.Is(err, net.ErrClosed) {
			break
		}

		connection.SetReadDeadline(time.Now().Add(READ_TIMEOUT))
		go HandleHttpRequest(connection)
	}

	listener.Close()
	os.Exit(0)
}

func HandleHttpRequest(connection net.Conn) {
	reader := bufio.NewReader(connection)
	defer connection.Close()

	requestLine, err := ParseRequestLine(reader)

	if err == io.EOF {
		return
	}

	if err != nil {
		fmt.Println("Failed to read request line:", err)
		return
	}

	fmt.Println(">", requestLine.method, requestLine.uri, requestLine.version)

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

		fmt.Println(">", fieldName+": "+fieldValue)
	}

	fmt.Println()

	if requestLine.version == "HTTP/1.1" {
		if requestLine.method == "GET" {
			path := filepath.Join(SERVE_DIR, requestLine.uri)
			stat, err := os.Stat(path)

			if errors.Is(err, os.ErrNotExist) {
				connection.Write([]byte("HTTP/1.1 404" + CRLF + CRLF))
				return
			} else if stat != nil && stat.IsDir() {
				entries, err := os.ReadDir(path)

				if err != nil {
					connection.Write([]byte("HTTP/1.1 500" + CRLF + CRLF))
					return
				}

				var sb strings.Builder

				for i := range len(entries) {
					sb.WriteString(entries[i].Name())

					if entries[i].IsDir() {
						sb.WriteString("/")
					}

					sb.WriteString("\n")
				}

				connection.Write([]byte("HTTP/1.1 200" + CRLF + CRLF + "Providing directory files\n\n" + sb.String()))
				return
			} else if err != nil {
				connection.Write([]byte("HTTP/1.1 500" + CRLF + CRLF))
				return
			}

			bytes, err := os.ReadFile(path)

			if err != nil {
				connection.Write([]byte("HTTP/1.1 500" + CRLF + CRLF))
				return
			}

			mimeType := DetermineMimeType(filepath.Ext(path))
			requestHeaders := []string{"Content-Type: " + mimeType, "Content-Length: " + strconv.Itoa(len(bytes))}

			var sb strings.Builder

			sb.WriteString("HTTP/1.1 200" + CRLF)

			for i := range len(requestHeaders) {
				sb.WriteString(requestHeaders[i])
				sb.WriteString(CRLF)
			}

			parts := strings.Split(sb.String(), CRLF)
			for _, p := range parts {
				if p != "" {
					fmt.Println("<", p)
				}
			}

			fmt.Println("< [Response body]")
			fmt.Println()

			sb.WriteString(CRLF)
			connection.Write(append([]byte(sb.String()), bytes...))

		} else {
			connection.Write([]byte("HTTP/1.1 405" + CRLF + CRLF))
		}
	} else {
		connection.Write([]byte("HTTP/1.1 505" + CRLF + CRLF))
	}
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

func DetermineMimeType(path string) string {
	mime := mime.TypeByExtension(filepath.Ext(path))
	if len(mime) != 0 {
		return mime
	} else {
		return "application/octet-stream"
	}
}
