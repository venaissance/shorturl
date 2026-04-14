# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/).

## [0.5.0] - 2026-04-11

### Phase 5: CI/CD + Observability

- Added GitHub Actions CI pipeline (lint -> test -> build -> docker)
- Added Prometheus metrics middleware (request count, duration, in-flight)
- Added `/metrics` endpoint for Prometheus scraping
- Added analytics click collector with async worker pool
- Added rate limiting middleware (token bucket algorithm)

## [0.4.0] - 2026-04-11

### Phase 4: Containerization

- Added multi-stage Dockerfile (builder + runtime, ~15MB final image)
- Added docker-compose.yml with app, MySQL, and Redis services
- Added Kubernetes manifests (Deployment, Service, ConfigMap)
- Added health check and readiness probe configuration

## [0.3.0] - 2026-04-11

### Phase 3: Microservice Patterns (Simulated)

- Added proto definition for short URL service (gRPC interface)
- Structured internal packages following microservice boundaries
- Documented service decomposition strategy in learning notes

## [0.2.0] - 2026-04-11

### Phase 2: Cache + High Concurrency

- Added Redis cache layer with read-through/write-through pattern
- Added Snowflake distributed ID generator (replacing MySQL auto-increment)
- Added Base62 encoding for short code generation
- Added cache integration tests with mock Redis

## [0.1.0] - 2026-04-11

### Phase 1: Monolith MVP

- Implemented URL shortening API (`POST /api/shorten`, `GET /:code`)
- Added MySQL persistence with GORM
- Added layered architecture (handler -> service -> repository)
- Added database auto-migration
- Added unit tests for all layers
- Added SQL initialization script
