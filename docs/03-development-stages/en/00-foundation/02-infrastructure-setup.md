# Infrastructure setup

- **Date:** 2026-11-30
- **Screen:** —
- **OpenSpec change:** `01-foundation`

## What was requested

After the foundational documents were written, setting up the infrastructure
needed for the application to come up. There is no business logic yet; the goal
is for the program to be able to start and stop, connect to the database, pass
the health check, and for all of this to run inside a Docker container.

## What was done

**Project layout:**

- `fullentegre/backend/cmd/server/main.go` — the program's entry point
- `fullentegre/backend/pkg/` — shared infrastructure packages
- `fullentegre/backend/modules/` — where the modules will go (empty for now)

**Infrastructure packages (`pkg/`):**

- `config/` — reading configuration from a YAML file, taking secrets from
  environment variables, validation
- `logger/` — a configurable log writer built on zap
- `database/pool.go` — pgx connection pool (open, close, health check)
- `database/migrate.go` — per-module schema steps (golang-migrate)
- `database/redact.go` — scrubbing passwords from error messages
- `httpserver/server.go` — Fiber HTTP server setup and startup
- `httpserver/health.go` — the `/health/live` and `/health/ready` endpoints
- `httpserver/recover.go` — panic protection (HTTP requests and background jobs)

**Startup and shutdown:**

- `main.go` sets up five steps in order: configuration → log → database → schema
  steps → HTTP server
- Graceful shutdown: signal catching with `signal.NotifyContext`, cleanup
  ordering with `defer`
- Docker HEALTHCHECK → `/health/ready` → database ping chain

**Docker and CI:**

- `Dockerfile` — two-stage build (Go compiler → clean runtime container)
- `docker-compose.yml` — PostgreSQL + application come up together
- `scripts/kontrol.ps1` — local development check script
- `.github/workflows/` — GitHub Actions CI

**Architecture rules:**

- `modules/arch_test.go` — the import test that enforces the layer rule
- The ROL / KALIP header in every file

## Context and code

| | |
|---|---|
| Context | none yet; modules will plug into this infrastructure |
| Schema and tables | migration infrastructure is ready, no table definition |
| Mechanism | configuration, connection pool, health check, panic protection |

## Applied decisions

- [ADR-0003](../../../02-architecture/adr/en/0003-go-ve-fiber.md) — Go and Fiber
- [ADR-0004](../../../02-architecture/adr/en/0004-modul-siniri.md) — module
  boundary and project tree
- [ADR-0005](../../../02-architecture/adr/en/0005-katmanlar.md) — layers and
  dependency direction
- [ADR-0017](../../../02-architecture/adr/en/0017-migration.md) — per-module
  schema steps
- [ADR-0027](../../../02-architecture/adr/en/0027-yasam-dongusu.md) — startup and
  shutdown order
- [ADR-0028](../../../02-architecture/adr/en/0028-yapilandirma.md) — configuration
- [ADR-0030](../../../02-architecture/adr/en/0030-derleme-ci.md) — build and CI
- [ADR-0036](../../../02-architecture/adr/en/0036-guvenlik-tabani.md) — security
  baseline (password scrubbing, no error leakage)

## What's next

The first job is to set up a context (bounded context) — the order module is
coming. The module's own `internal/` structure, its ports/adapters, and its
migration files will sit on this infrastructure.
