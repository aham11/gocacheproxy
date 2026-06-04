# GoCacheProxy

GoCacheProxy is a small HTTP caching proxy written in Go.

The goal of this project is to learn how to build concurrent Go applications using interfaces, HTTP handlers, dependency injection, caching, structured logging and testing.

## Project Goal

When a client sends a request:

```text
GET /posts/1
```
the proxy first checks whether the response is already stored in memory.

### Cache Miss

If the response is not present in the cache:

1. The proxy sends the request to the upstream API.
2. The upstream response is downloaded.
3. The response is stored in the cache.
4. The response is returned to the client.

```text
Client
   |
   v
Proxy
   |
   +---- Cache Miss ----> Upstream API
                               |
                               v
                         JSON Response
                               |
                               v
                      Store in Cache
                               |
                               v
                           Client
```
### Cache Hit

If the response is already cached:

1. The proxy reads the value directly from memory.
2. No upstream request is performed.
3. The cached response is returned immediately.

```text
Client
   |
   v
Proxy
   |
   +---- Cache Hit ----> Memory Cache
                               |
                               v
                           Client
```
## Features

- HTTP proxy handler
- In-memory cache
- Cache hit / cache miss behavior
- Upstream HTTP requests
- Structured logging using log/slog
- Thread-safe cache implementation using sync.Map
- Unit tests
- Race detection support

## Architecture

```text
cmd/gocacheproxy
        |
        v
     Handler
        |
        +------ Cache Interface
        |
        +------ HTTP Client
```
## Project Tree

```text
gocacheproxy/
├── cmd/
│   └── gocacheproxy/
│       └── main.go
├── internal/
│   ├── cache/
│   │   ├── memory.go
│   │   └── memory_test.go
│   ├── logging/
│   │   └── logger.go
│   └── proxy/
│       └── handler.go
├── .gitignore
├── go.mod
└── README.md
```

### Cache Package

The cache package stores responses in memory.

The implementation uses sync.Map, which provides safe concurrent access without manually managing mutexes.

Methods:

```go
Get(key string) ([]byte, bool)
Set(key string, value []byte)
```
### Proxy Package

The proxy package contains the HTTP handler.

Responsibilities:

- Receive incoming requests
- Check the cache
- Fetch data from the upstream service
- Store responses in the cache
- Return data to the client

### Logging Package

The project uses Go's structured logging package (log/slog).

Example output:

```text
time=2026-06-04T08:46:56+01:00 level=INFO msg="cache miss" key=/posts/1
```
Logged events:

- incoming request
- cache hit
- cache miss
- upstream fetch
- response cached

## Running the Project

Start the server:

```bash
go run ./cmd/gocacheproxy
```
The server listens on:

```text
localhost:8082
```
## Example

First request:

```bash
curl localhost:8082/posts/1
```
Output:

```text
CACHE MISS:
...
```
Second request:

```bash
curl localhost:8082/posts/1
```
Output:

```text
CACHE HIT:
...
```
## Testing

Run all tests:

```bash
go test ./...
```
Run race detection:

```bash
go test -race ./...
```
## Concepts Practiced

This project was built to practice:

- Interfaces
- Dependency Injection
- HTTP Handlers
- HTTP Clients
- Concurrency
- sync.Map
- Structured Logging (slog)
- Unit Testing
- Race Detection
