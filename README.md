# A simple HTTP/1.1 server built in Go

This project aims to be a simple implementation of a small HTTP/1.1
server. It doesn't use the `net/http` library or any 3rd party libraries.

Built for learning how HTTP works under the hood, not for covering the
entire specification.

## Feature roadmap

- [x] Accept TCP connections
- [x] Parse request line
- [x] Parse headers
- [ ] Write valid responses
- [ ] Request bodies (`Content-Length`)
- [ ] Routing, 404/405/400
- [ ] Concurrent connections
- [ ] Keep-alive and timeouts
- [ ] Tests (unit + integration)

## Running the project

Run `go run .` to start the http server.
Run `curl -v localhost:8080` to see verbose output and check if the http server responds.

## License

See [LICENSE](LICENSE)