# go-observability-playground

A hands-on playground to experience Go observability tools in one place.

A demo app with intentional performance problems (N+1 queries, missing indexes, slow endpoints, random errors) lets you
see how each tool detects and visualizes issues.

## Tools

| Tool                                            | Type                   | What you learn                                      | Web UI                |
|-------------------------------------------------|------------------------|-----------------------------------------------------|-----------------------|
| [http-tap](https://github.com/mickamy/http-tap) | HTTP proxy             | Request/response inspection, per-endpoint stats     | http://localhost:9081 |
| [sql-tap](https://github.com/mickamy/sql-tap)   | SQL proxy              | Query visualization, N+1 detection, EXPLAIN         | http://localhost:9082 |
| [tapbox](https://github.com/mickamy/tapbox)     | HTTP+SQL unified proxy | Correlated HTTP and SQL trace view                  | http://localhost:9083 |
| [grpc-tap](https://github.com/mickamy/grpc-tap) | gRPC proxy             | gRPC method calls, request/response bodies          | http://localhost:9084 |
| [go-trace](https://github.com/mickamy/go-trace) | AST rewriting          | Full trace from HTTP to function to SQL, analytics  | TUI                   |
| [trc](https://github.com/mickamy/trc)           | Network capture        | Inter-service communication, service dependency map | TUI                   |

## Prerequisites

- Docker / Docker Compose
- Go 1.26+ (only for go-trace and trc)

## Quick Start

```bash
# Start everything (first run takes a few minutes to go install tools)
docker compose up --build

# Stop
docker compose down

# Full cleanup including volumes
docker compose down -v
```

A client container automatically generates traffic once services are ready.
Open the Web UIs to see problems being visualized in real time.

## Architecture

```
┌──────────────────────────────────────────────────────────┐
│  client (traffic generator)                              │
│  └─ sends HTTP requests every 3 seconds                  │
└────────┬──────────────┬──────────────┬───────────────────┘
         │              │              │
    http-tap:9080  tapbox:8090    gateway:8081
         │              │              │
         v              v              ├──► grpc-tap:50051 ──► user-service
     app:8080       app:8080           └──► post-service ──► user-service
         │                                       │
    sql-tap:5433                            postgres:5432
         │
    postgres:5432
```

### Monolith App

An ISUCON-style simple Web API with intentional performance issues.

| Endpoint             | Problem                                  |
|----------------------|------------------------------------------|
| `GET /api/users`     | N+1 (individual COUNT per user)          |
| `GET /api/users/:id` | Slow query (no index on `posts.user_id`) |
| `POST /api/users`    | Multiple INSERTs in a transaction        |
| `GET /api/posts`     | Normal (baseline for comparison)         |
| `GET /api/slow`      | `time.Sleep` + heavy query               |
| `GET /api/error`     | Random 500 errors                        |

### Microservices (gateway / user-service / post-service)

The gateway accepts HTTP and delegates to internal gRPC services.
Used for grpc-tap and trc demos.

## Tool Guide

### Recommended Order

**http-tap → sql-tap → go-trace → tapbox → grpc-tap → trc**

From discovery to deep-dive, outside to inside.

### 1. http-tap — See HTTP requests

Web UI: http://localhost:9081 | TUI: `http-tap localhost:9090`

- Notice `/api/slow` has significantly higher response times
- Spot 500 errors on `/api/error`
- Use per-endpoint stats to identify bottlenecks

### 2. sql-tap — See SQL queries

Web UI: http://localhost:9082 | TUI: `sql-tap localhost:9091`

- See a flood of `SELECT COUNT(*) FROM posts WHERE user_id = $1` on `/api/users` — that's N+1
- Run EXPLAIN to confirm `posts.user_id` uses a sequential scan

### 3. go-trace — Full function-level tracing

```bash
# Run on host (outside Docker)
cd app
DATABASE_URL=postgres://playground:playground@localhost:5432/playground?sslmode=disable \
  go-trace run .

# In another terminal
curl http://localhost:8080/api/users

# Press 'a' in the TUI for analytics view
```

Traces the entire call chain: HTTP → function → SQL.
Check the Endpoint / SQL / Function / N+1 tabs in analytics.

> **Note**: go-trace uses AST rewriting, so it runs on the host separately from the Docker app.
> Connect directly to postgres, not through sql-tap.

### 4. tapbox — Correlated HTTP + SQL view

Web UI: http://localhost:9083

Requests routed through tapbox's HTTP proxy appear as traces.
See HTTP requests and their associated SQL queries in a single view.

### 5. grpc-tap — See gRPC calls

Web UI: http://localhost:9084 | TUI: `grpc-tap localhost:9092`

Visualizes gRPC calls between gateway and user-service.
Inspect method names, request/response payloads, and latency.

### 6. trc — See inter-service communication

```bash
# Run on host
trc -n go-observability-playground_default
```

Captures packets on the Docker network and displays them in a TUI.

- **Watch**: Live traffic
- **Tree**: Trace correlation
- **Map**: Service dependency graph

## Ports

| Port | Service                 |
|------|-------------------------|
| 5432 | PostgreSQL              |
| 8081 | gateway (microservices) |
| 9080 | http-tap proxy          |
| 9081 | http-tap Web UI         |
| 9082 | sql-tap Web UI          |
| 9083 | tapbox Web UI           |
| 9084 | grpc-tap Web UI         |
| 9090 | http-tap gRPC (for TUI) |
| 9091 | sql-tap gRPC (for TUI)  |
| 9092 | grpc-tap gRPC (for TUI) |

## License

[MIT](LICENSE)
