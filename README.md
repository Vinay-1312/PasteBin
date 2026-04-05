# SnipShare

A production-scale gist platform for sharing code snippets.

## Architecture

```
┌─────────────────────────────────────────────────────────────┐
│                         Nginx (SSL)                          │
└────────────────┬──────────────────────┬─────────────────────┘
                 │                      │
        ┌────────▼────────┐   ┌─────────▼──────────┐
        │   Go API (8080) │   │  Next.js (3000)     │
        └────────┬────────┘   └────────────────────┘
                 │
    ┌────────────┼──────────────┬──────────────────┐
    │            │              │                  │
┌───▼───┐  ┌────▼────┐  ┌──────▼──────┐  ┌───────▼───────┐
│  PG   │  │  Redis  │  │  RabbitMQ   │  │Elasticsearch  │
└───────┘  └─────────┘  └──────┬──────┘  └───────▲───────┘
    │                          │                  │
    │                   ┌──────▼──────┐    ┌──────┴──────┐
    │                   │   Worker    │    │   Indexer   │
    │                   └─────────────┘    └──────▲──────┘
    │                                             │
    └─────────────────────────────────────────────┘
         PostgreSQL CDC → Debezium → Kafka → Indexer
```

## Tech Stack

- **Backend**: Go 1.22, Chi router, pgx
- **Frontend**: Next.js 14 App Router, TypeScript, Tailwind CSS, CodeMirror 6
- **Database**: PostgreSQL 16 (with logical replication)
- **Cache**: Redis 7
- **Queue**: RabbitMQ 3.13
- **Search**: Elasticsearch 8
- **CDC**: Debezium + Kafka (Confluent Platform 7.6)

## Prerequisites

- Docker & Docker Compose
- Go 1.22+
- Node.js 20+
- psql (PostgreSQL client)

## Local Development

### 1. Start infrastructure services

```bash
make docker-up
# or specific services:
docker compose -f deployments/docker-compose.dev.yml up -d postgres redis rabbitmq elasticsearch
```

### 2. Run database migrations

```bash
make migrate-up
```

### 3. Start the API server

```bash
go run ./cmd/api
```

### 4. Start the worker

```bash
go run ./cmd/worker
```

### 5. Start the frontend

```bash
cd frontend
npm install
npm run dev
```

### 6. (Optional) Set up Kafka/CDC pipeline

```bash
make kafka-up
make debezium-setup
go run ./cmd/indexer
```

## Running Tests

```bash
# Unit/integration tests (requires running PostgreSQL)
DATABASE_URL=postgres://snipshare:snipshare@localhost:5432/snipshare?sslmode=disable go test ./...

# Or with make
make test
```

## Production Deployment

1. Copy `.env.example` to `.env` and fill in secrets.
2. Build and push images:
   ```bash
   docker compose -f deployments/docker-compose.prod.yml build
   ```
3. Place SSL certificates in `nginx_certs` volume (or use Let's Encrypt).
4. Start all services:
   ```bash
   docker compose -f deployments/docker-compose.prod.yml up -d
   ```

## API Documentation

### Authentication

#### `POST /api/v1/auth/register`
```json
{ "username": "alice", "email": "alice@example.com", "password": "secret123" }
```

#### `POST /api/v1/auth/login`
```json
{ "email": "alice@example.com", "password": "secret123" }
// Returns: { "access_token": "...", "refresh_token": "..." }
```

#### `POST /api/v1/auth/refresh`
```json
{ "refresh_token": "..." }
// Returns: { "access_token": "..." }
```

#### `POST /api/v1/auth/api-keys` (auth required)
```json
{ "label": "my-script" }
// Returns: { "key": "...", "label": "my-script" }
```

### Gists

#### `POST /api/v1/gists` (auth required)
```json
{
  "title": "My Snippet",
  "description": "Optional",
  "is_public": true,
  "files": [
    { "filename": "main.go", "language": "go", "content": "package main..." }
  ]
}
```

#### `GET /api/v1/gists?page=1&limit=20`
Returns paginated list of public gists.

#### `GET /api/v1/gists/:shortCode`
Returns full gist with files.

#### `GET /api/v1/gists/:shortCode/raw/:filename`
Returns raw file content as plain text.

#### `PUT /api/v1/gists/:shortCode` (auth required, owner only)
Same body as POST.

#### `DELETE /api/v1/gists/:shortCode` (auth required, owner only)

#### `POST /api/v1/gists/:shortCode/fork` (auth required)

#### `GET /api/v1/gists/:shortCode/versions`

### Users

#### `GET /api/v1/users/:username`
#### `GET /api/v1/users/:username/gists`
#### `GET /api/v1/me` (auth required)
#### `PUT /api/v1/me` (auth required)

### Search

#### `GET /api/v1/search?q=hello+world&language=go&page=1&limit=20`

## Environment Variables

| Variable | Default | Description |
|---|---|---|
| `PORT` | `8080` | API server port |
| `DATABASE_URL` | `postgres://snipshare:snipshare@localhost:5432/snipshare?sslmode=disable` | PostgreSQL DSN |
| `REDIS_ADDR` | `localhost:6379` | Redis address |
| `REDIS_PASSWORD` | `` | Redis password |
| `RABBITMQ_URL` | `amqp://guest:guest@localhost:5672/` | RabbitMQ URL |
| `ELASTICSEARCH_URL` | `http://localhost:9200` | Elasticsearch URL |
| `JWT_SECRET` | `change-me-in-production` | JWT signing secret |
| `ALLOWED_ORIGINS` | `http://localhost:3000` | CORS allowed origins (comma-separated) |
| `KAFKA_BROKERS` | `localhost:9092` | Kafka broker addresses |
| `KAFKA_GROUP_ID` | `elasticsearch-indexer` | Kafka consumer group |
| `NEXT_PUBLIC_API_URL` | `` | API base URL for frontend (empty = same host) |
