# A simple HTTP/1.1 server built in Go

This project aims to be a simple implementation of a small HTTP/1.1
server. It doesn't use the `net/http` library or any 3rd party libraries.

Built for learning how HTTP works under the hood, not for covering the
entire specification.

## Feature roadmap

- [x] Accept TCP connections
- [ ] Parse request line
- [ ] Parse headers
- [ ] Write valid responses
- [ ] Request bodies (`Content-Length`)
- [ ] Routing, 404/405/400
- [ ] Concurrent connections
- [ ] Keep-alive and timeouts
- [ ] Tests (unit + integration)

## Setup

Run `go run .`

## License

See [LICENSE](LICENSE)