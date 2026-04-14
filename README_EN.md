# shorturl

[![Go](https://img.shields.io/badge/Go-1.26-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![Tests](https://img.shields.io/github/actions/workflow/status/venaissance/shorturl/ci.yml?label=tests&logo=github)](https://github.com/venaissance/shorturl/actions)
[![License](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

**A URL shortener built from scratch in Go — designed for frontend engineers to learn backend from zero.**

> Built by a frontend engineer who needed to quickly fill the gap in distributed systems, databases, caching, containerization, and CI/CD for full-stack roles. Every line of code has detailed comments with frontend analogies (Express ↔ Gin, localStorage ↔ Redis, Vercel ↔ K8s). If you're a frontend developer looking to understand how backends really work, this is for you.

## Why This Project?

As a frontend engineer, you already know HTTP, JSON, async programming, and deployment (Vercel/Netlify). But backend interviews ask about things you've never touched:

| What they ask | What you know | What this project teaches |
|---------------|--------------|--------------------------|
| "Design a URL shortener" | Nothing | The whole thing, from scratch |
| "How does caching work?" | Browser cache, localStorage | Redis Cache-Aside, TTL, penetration protection |
| "Distributed ID generation?" | `crypto.randomUUID()` | Snowflake: timestamp + worker + sequence |
| "Rate limiting algorithms?" | `debounce` / `throttle` | Token bucket (server-side, protects the DB) |
| "Docker & Kubernetes?" | Vercel auto-deploys | Dockerfile, Compose, K8s manifests |
| "Database design?" | `localStorage.setItem()` | MySQL indexes, B+ tree, connection pooling |
| "CI/CD pipeline?" | `git push` → Vercel builds | GitHub Actions: lint → test → build → Docker |

## Frontend ↔ Backend Concept Map

| Frontend | Backend (this project) | Key Difference |
|----------|----------------------|----------------|
| Express / Koa | Gin | Same middleware pattern, but Go is compiled + concurrent |
| `fetch('/api')` | `db.Where().First()` | Frontend calls API, backend calls database |
| localStorage / sessionStorage | Redis | Both are key-value stores; Redis is shared across servers |
| `npm install` → node_modules | `go mod tidy` → global cache | Go doesn't have node_modules, deps are shared |
| `npm run build` → dist/ | `go build` → single binary | Go compiles to one file, no runtime needed |
| Vercel / Netlify | Docker + K8s | Frontend: platform handles everything. Backend: you manage it |
| `.env` | ConfigMap / Secret | Same idea, but K8s manages it across many machines |
| Sentry | Prometheus + Grafana | Sentry catches errors; Prometheus tracks metrics over time |
| `console.log` | Structured JSON logs | Backend logs need to be machine-parseable for search |
| `Promise.all()` | goroutines + WaitGroup | JS fakes parallelism; Go does it for real |
| ESLint + Prettier | golangci-lint | Same concept, different ecosystem |

## Features

- **URL Shortening** -- Shorten long URLs with Base62-encoded Snowflake IDs
- **302 Redirect** -- Temporary redirects for accurate click tracking
- **Click Analytics** -- Async event collection with concurrent consumers
- **Redis Caching** -- Cache-aside pattern with 30-minute TTL
- **Rate Limiting** -- Token bucket algorithm (100 req/s, burst 200)
- **Prometheus Metrics** -- Request latency histograms and counters
- **Docker Ready** -- Multi-stage build producing a ~15MB image
- **CI Pipeline** -- GitHub Actions: lint, test, build, Docker build
- **K8s Manifests** -- Deployment, Service, and ConfigMap included

## Architecture

```
                     ┌──────────────────────────────────────────┐
                     │              Gin HTTP Router              │
                     │  /api/v1/shorten  /:code  /api/v1/stats  │
                     └────────────┬─────────────────────────────┘
                                  │
                     ┌────────────▼─────────────────────────────┐
                     │            Handler (Controller)           │
                     └────────────┬─────────────────────────────┘
                                  │
                     ┌────────────▼─────────────────────────────┐
                     │         Service (Business Logic)          │
                     │  Snowflake ID → Base62 → Short Code       │
                     └──┬─────────┬──────────────┬──────────────┘
                        │         │              │
               ┌────────▼──┐ ┌───▼────┐  ┌──────▼───────┐
               │ Repository │ │  Cache │  │  Analytics   │
               │  (MySQL)   │ │ (Redis)│  │ (Collector)  │
               └────────────┘ └────────┘  └──────────────┘
```

## Tech Stack

| Layer | Technology | Purpose |
|-------|-----------|---------|
| Language | Go 1.26 | Static binary, built-in concurrency |
| HTTP | Gin | High-performance router with middleware |
| ORM | GORM | Database operations with auto-migration |
| Database | MySQL 8.0 | Persistent storage for URL mappings |
| Cache | Redis 7 | Cache-aside pattern for read acceleration |
| ID Generation | Snowflake | Distributed unique ID (41-bit ts + 10-bit worker + 12-bit seq) |
| Encoding | Base62 | Compact URL-safe short codes |
| Monitoring | Prometheus | Metrics collection (latency, request count) |
| Containerization | Docker + Compose | Multi-stage build, service orchestration |
| Orchestration | Kubernetes | Deployment, Service, ConfigMap manifests |
| CI/CD | GitHub Actions | Lint, test, build, Docker build pipeline |

## Quick Start

### Prerequisites

- Go 1.26+
- Docker & Docker Compose
- Make

### 1. Clone and install dependencies

```bash
git clone https://github.com/venaissance/shorturl.git
cd shorturl
make deps
```

### 2. Start infrastructure (MySQL + Redis)

```bash
docker compose up -d mysql redis
```

### 3. Run the service

```bash
make run
```

The server starts at `http://localhost:8080`.

## API Reference

### POST /api/v1/shorten

Create a short URL.

```bash
curl -X POST http://localhost:8080/api/v1/shorten \
  -H "Content-Type: application/json" \
  -d '{"url": "https://github.com/venaissance/shorturl"}'
```

Response `201 Created`:
```json
{
  "short_url": "http://localhost:8080/aB3x9K",
  "short_code": "aB3x9K",
  "original_url": "https://github.com/venaissance/shorturl"
}
```

### GET /:code

Redirect to the original URL (302).

```bash
curl -L http://localhost:8080/aB3x9K
```

### GET /api/v1/stats/:code

Get click statistics for a short URL.

```bash
curl http://localhost:8080/api/v1/stats/aB3x9K
```

Response `200 OK`:
```json
{
  "short_code": "aB3x9K",
  "total_clicks": 42
}
```

## Project Structure

```
.
├── cmd/api/main.go            # Entry point: DI wiring and server bootstrap
├── configs/config.go          # Configuration management
├── internal/
│   ├── handler/               # HTTP handlers (request parsing, response)
│   ├── service/               # Business logic (shorten, resolve, analytics)
│   ├── repository/            # Database CRUD operations (GORM)
│   ├── model/                 # Data models (maps to MySQL tables)
│   ├── cache/                 # Redis cache-aside implementation
│   ├── analytics/             # Async click event collector
│   ├── middleware/             # Rate limiter, Prometheus metrics
│   ├── database/              # MySQL connection setup
│   └── util/                  # Snowflake ID generator, Base62 encoding
├── proto/shorturl.proto       # gRPC service definition (Phase 3)
├── k8s/                       # Kubernetes manifests
│   ├── deployment.yaml
│   ├── service.yaml
│   └── configmap.yaml
├── scripts/init.sql           # Database initialization script
├── docs/                      # Learning notes for each phase
├── Dockerfile                 # Multi-stage build (~15MB final image)
├── docker-compose.yml         # App + MySQL + Redis orchestration
├── Makefile                   # Dev commands (run, build, test, db-*)
└── .github/workflows/ci.yml  # CI pipeline (lint → test → build → docker)
```

24 Go source files across 13 packages.

## Learning Path

Structured in 5 phases. Each phase has:
- **Learning notes** with frontend analogies (`docs/phaseN-learning.md`)
- **Interactive quizzes** you can open in a browser (`docs/phaseN-quiz.html`)
- All code is heavily commented — every Go concept is explained with a TypeScript/JS equivalent

| Phase | What You'll Learn | Frontend Analogy | Docs |
|-------|------------------|-----------------|------|
| 1 | Go basics, HTTP server, MySQL, layered architecture | "Like building an Express API with Prisma" | [Phase 1](docs/phase1-learning.md) |
| 2 | Redis caching, Snowflake ID, rate limiting, benchmarking | "Like adding localStorage cache + UUID + throttle" | [Phase 2](docs/phase2-learning.md) |
| 3 | Microservice patterns, async events, gRPC/Protobuf | "Like splitting a monorepo into packages + EventEmitter" | [Phase 3](docs/phase3-learning.md) |
| 4 | Docker, Docker Compose, Kubernetes manifests | "Like going from Vercel to managing your own infra" | [Phase 4](docs/phase4-learning.md) |
| 5 | CI/CD pipeline, Prometheus metrics, observability | "Like GitHub Actions + Sentry but for backend" | [Phase 5](docs/phase5-learning.md) |

Also included: [Dev-to-Production Guide](docs/dev-to-production-guide.md) — a detailed breakdown of how services go from code to production at scale, comparing frontend and backend workflows side by side.

## Testing

Run all tests:

```bash
make test
```

The project has **52 test cases** across 9 packages:

| Package | Tests | What's Covered |
|---------|-------|---------------|
| handler | 9 | HTTP endpoints, error responses, E2E flow |
| service | 7 | Shorten/Resolve, idempotency, cache hit, expiration |
| repository | 7 | CRUD, duplicate detection, update |
| cache | 6 | Redis get/set, TTL expiration, penetration protection |
| analytics | 6 | Event collection, concurrency, graceful shutdown |
| middleware | 5 | Rate limiting, Prometheus metrics |
| model | 4 | Expiration logic, table name |
| util | 8 | Base62 encode/decode, Snowflake uniqueness/concurrency |

Run with race detection:

```bash
go test -v -count=1 -race ./...
```

## Try It Out

Start the service (`make run`), then experiment with these commands:

### Create short links

```bash
# Shorten Google
curl -s -X POST http://localhost:8080/api/v1/shorten \
  -H "Content-Type: application/json" \
  -d '{"url": "https://www.google.com"}' | python3 -m json.tool

# Shorten YouTube
curl -s -X POST http://localhost:8080/api/v1/shorten \
  -H "Content-Type: application/json" \
  -d '{"url": "https://www.youtube.com"}' | python3 -m json.tool
```

### Test redirect

Open the returned `short_url` in a browser, or:

```bash
curl -v http://localhost:8080/YOUR_SHORT_CODE 2>&1 | grep "< Location"
```

### Click analytics

```bash
# Generate some clicks
for i in {1..10}; do curl -s -o /dev/null http://localhost:8080/YOUR_SHORT_CODE; done

# Check stats
curl -s http://localhost:8080/api/v1/stats/YOUR_SHORT_CODE | python3 -m json.tool
```

### Inspect Redis cache

```bash
redis-cli keys "short:*"              # See what's cached
redis-cli get "short:YOUR_SHORT_CODE" # See the cached URL
redis-cli ttl "short:YOUR_SHORT_CODE" # Check remaining TTL (seconds)
```

### Inspect MySQL data

```bash
mysql -u root -proot123 -e \
  "SELECT id, short_code, LEFT(original_url,40) as url FROM shorturl.short_urls;" 2>/dev/null
```

### Prometheus metrics

```bash
# See request counts by endpoint and status code
curl -s http://localhost:8080/metrics | grep http_requests_total

# See latency distribution
curl -s http://localhost:8080/metrics | grep http_request_duration
```

### Rate limiting

```bash
# Normal traffic (under limit) -- all 302
hey -n 100 -c 10 -disable-redirects http://localhost:8080/YOUR_SHORT_CODE 2>&1 | grep "Status"

# Burst traffic (over limit) -- some 429
hey -n 300 -c 50 -disable-redirects http://localhost:8080/YOUR_SHORT_CODE 2>&1 | grep -E "\[302\]|\[429\]"
```

The rate limiter allows 100 req/s with a burst of 200. Excess requests get `429 Too Many Requests`.

## Benchmarks

Resolve performance comparison (Apple M4 Pro):

| Scenario | ops/sec | ns/op | allocs/op | B/op |
|----------|---------|-------|-----------|------|
| With Redis cache | ~25,700 | 45,680 | 8 | 264 |
| Without cache (MySQL only) | ~9,200 | 123,405 | 75 | 4,667 |

Redis cache delivers **2.7x throughput** with **94% fewer allocations**.

Stress test results (rate limiter disabled, single machine):

| Concurrency | Requests | QPS | Avg Latency | Failures |
|-------------|----------|-----|-------------|----------|
| 100 | 5,000 | 20,586 | 4.8ms | 0 |
| 200 | 10,000 | 23,058 | 8.5ms | 0 |
| 500 | 50,000 | 25,877 | 19.1ms | 0 |

Run benchmarks locally:

```bash
go test -bench=. -benchmem ./internal/service/
```

## Author

**MiDaWang** — Focused on AI Agent full-stack development

- [Zhihu (Chinese)](https://www.zhihu.com/people/midawang/posts)
- [GitHub](https://github.com/venaissance)

If this project helped you, a Star would be appreciated. Feel free to open Issues for questions.

## License

[MIT](LICENSE)
