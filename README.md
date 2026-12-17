# One More Mile — Go Backend Server

High-performance **Go** backend (`one-more-mile/server`) designed with **OpenAPI**, **sqlc** type-safe SQL code generation, **Firebase Admin SDK**, **AWS S3** object storage, and **WebSocket** real-time communication.

## Tech Stack

- Go 1.26
- sqlc & PostgreSQL
- OpenAPI (`openapi.yaml`)
- Firebase Admin Go SDK v4
- AWS SDK Go v2 (S3)
- FastHTTP WebSockets & Validator v10

## Project Structure

- `main.go` — Server entry point
- `internal/` — Application services, handlers, and domain logic
- `db/` & `sqlc.yaml` — Database schemas, queries, and sqlc config
- `openapi.yaml` — API contract specification

## Getting Started

```bash
git clone https://github.com/krishna-tech1/one-more-mile-server.git
cd one-more-mile-server && cp .env.example .env
go mod download && go run .
```

## License

Licensed under the [MIT License](./LICENSE).
