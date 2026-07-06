# URL Shortener

A URL shortening REST API built in Go. Users register, authenticate via JWT, and create short links that redirect to original URLs. Hot URLs are served from Redis cache to avoid repeated database hits. Click tracking is handled asynchronously via goroutines so redirects are never blocked by database writes.

## Features

- JWT authentication — register, login, protected routes
- URL shortening with configurable expiry
- Redis cache-aside pattern — redirects served from memory on cache hit
- Async click tracking — goroutine fires DB increment without blocking the redirect
- URL expiry enforcement — expired links return 410 Gone
- Order history via `GET /stats/:code`
- PostgreSQL persistence via GORM
- Docker Compose — spins up app, Postgres, and Redis with one command

## Stack

- **Go** — application runtime
- **Gin** — HTTP router
- **GORM** — ORM for PostgreSQL
- **PostgreSQL** — persistent storage
- **Redis** — URL cache with TTL
- **JWT** — stateless authentication
- **BCrypt** — password hashing
- **Docker Compose** — service orchestration

## Project Structure

```
url-shortener/
├── main.go       — Gin server, routes, JWT middleware
├── handlers.go   — HTTP handler functions
├── db.go         — GORM connection, queries
├── redis.go      — Redis connection, cache get/set/delete
├── auth.go       — JWT generation and validation
├── models.go     — shared structs
├── docker-compose.yml
└── Dockerfile
```

## API Endpoints

| Method | Path | Auth | Description |
|--------|------|------|-------------|
| POST | `/register` | No | Create a new account |
| POST | `/login` | No | Get JWT token |
| POST | `/shorten` | Yes | Shorten a URL |
| GET | `/:code` | No | Redirect to original URL |
| GET | `/stats/:code` | Yes | Get click stats for a short URL |

### Register
```
POST /register
Body: {"username": "xyz123", "password": "test123"}
```

### Login
```
POST /login
Body: {"username": "xyz123", "password": "test123"}
Response: {"token": "<jwt>"}
```

### Shorten
```
POST /shorten
Header: Authorization: Bearer <token>
Body: {"url": "https://www.google.com", "expiry_days": 7}
Response: {"short_url": "http://localhost:8080/abc12345", "code": "abc12345", "expires_in": 7}
```

### Redirect
```
GET /abc12345
→ 301 redirect to https://www.google.com
```

### Stats
```
GET /stats/abc12345
Header: Authorization: Bearer <token>
Response: {"id": 1, "code": "abc12345", "original_url": "https://...", "clicks": 42, ...}
```

## Running Locally

**Prerequisites:** Docker and Docker Compose installed.

```bash
git clone https://github.com/DeepstuffxP/url-shortener-go.git
cd url-shortener-go
docker-compose up --build
```

API available at `http://localhost:8080`.

To run without Docker, start Postgres and Redis manually then:
```bash
export DATABASE_URL="postgres://postgres:password@localhost:5432/urlshortener?sslmode=disable"
export REDIS_URL="redis://localhost:6379"
export JWT_SECRET="your-secret-here"
go run .
```

## How the Cache Works

Every redirect request checks Redis first using the short code as the key:

- **Cache hit** — original URL returned from memory instantly, Postgres never touched
- **Cache miss** — Postgres queried, result stored in Redis with 24-hour TTL for future requests

This means a popular short URL can handle thousands of redirects per second without any database load after the first hit.

## Async Click Tracking

```go
go incrementClicks(code) // fires in background
c.Redirect(http.StatusMovedPermanently, originalURL) // returns immediately
```

The redirect response returns to the user instantly. The click counter increment happens in a separate goroutine — the user never waits for the database write.
