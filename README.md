# Go API TDD Example

This project demonstrates a simple Go API built using Test-Driven Development (TDD) principles.

## Features
- Minimal REST API in Go
- Example of TDD workflow
- Simple JSON response at root endpoint (`/`)

## Getting Started

### Prerequisites
- Go 1.18 or newer

### Running the API

```
go run main.go
```

The server will start on `localhost:8080` by default.

### Example Request

```
curl http://localhost:8080/
```

**Response:**
```
{"message":"Hello, world!"}
```

## Running Tests

```
go test
```

## License

MIT
