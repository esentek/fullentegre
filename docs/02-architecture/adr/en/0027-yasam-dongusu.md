# ADR-0027 — Application lifecycle

- **Status:** Accepted
- **Date:** 2026-11-29
- **Decision owner:** Software developer
- **Related:** [ADR-0015](0015-manuel-dependency-injection.md), [ADR-0017](0017-migration.md), [ADR-0018](0018-outbox-iscisi.md), [ADR-0023](0023-senkronizasyon.md)

## Context

Several things run in the application at the same time:

```
HTTP server            waiting for requests
outbox worker          goroutine + ticker
order scheduler        goroutine + ticker
product scheduler      goroutine + ticker
supplier scheduler     goroutine + ticker
```

Two questions: what is the startup order, and how are these stopped on shutdown.

Shutdown matters, because a job interrupted halfway leaves data behind: the
outbox worker published the event but could not mark the row, or a sync round
was cut off halfway through a page.

## Decision

### Startup order

```
1  read config.yaml and .env            ([ADR-0028](0028-yapilandirma.md))
2  set up logging                        ([ADR-0026](0026-gozlemlenebilirlik.md))
3  open the database pool
4  run the migrations                    ([ADR-0017](0017-migration.md))
      if it fails THE APPLICATION DOES NOT START
5  build the modules                     ([ADR-0015](0015-manuel-dependency-injection.md))
6  start the outbox worker and the schedulers
7  start the HTTP server
```

The migration step is before HTTP. If the schema is not at the expected version,
requests are not accepted.

### Shutdown (graceful shutdown)

```go
rootCtx, cancel := signal.NotifyContext(context.Background(),
    os.Interrupt, syscall.SIGTERM)
defer cancel()
```

`rootCtx` passes to all background jobs. When `Ctrl+C` or `SIGTERM` arrives:

```
1  rootCtx is cancelled
2  the HTTP server stops accepting new requests, finishes the current ones
      time limit: 15 s
3  the schedulers and the outbox worker leave their loops
      if a round is running it is cancelled via ctx
4  the database pool closes
5  the process exits
```

If the time limit elapses the process exits anyway; it does not wait forever.

The cancellation behavior of background jobs: when `ctx` is cancelled, **the
running round is cut off halfway**. The reason this is safe is two earlier
decisions — page-by-page progress recording
([ADR-0023](0023-senkronizasyon.md)) and idempotency
([ADR-0019](0019-idempotency.md)). A round left halfway continues where it left
off at the next startup.

### Healthcheck

Two endpoints, in the `api/` layer:

```
GET /health/live     is the process up
                     always returns 200, depends on nothing

GET /health/ready    is it ready to accept requests
                     issues a simple query to the database
                     checks whether the migrations are done
                     if it fails, 503
```

The reason they are separate: the "up but not ready" state is real. While
migrations run at startup, the process is up but should not accept requests.

The desktop client can use these endpoints to show a "backend ready" indicator.

### Panic protection

Every goroutine round is wrapped with `recover`:

```go
func (p *Poller) runOnce(ctx context.Context) {
    defer func() {
        if r := recover(); r != nil {
            p.log.Error("tur panik", "ad", p.name, "panik", r)
        }
    }()
    p.work(ctx)
}
```

Rationale: a single process ([ADR-0002](0002-moduler-monolit.md)). A panic in a
sync round brings down the whole application; in an office setting this is
unacceptable.

`recover` is used only at the goroutine boundary, not to carry errors
([ADR-0024](0024-hata-yonetimi.md)).

## Why not the others

### Doing nothing on shutdown (killing the process)

The least code. An HTTP request cut off halfway returns as an error to the user,
a transaction cut off halfway is rolled back (PostgreSQL does it automatically
when the connection drops).

No data loss, but a poor user experience: if the shutdown happens the moment the
save button is pressed, the user does not know whether the save happened. The
15-second wait removes this situation.

### Running the migration after HTTP

The application starts faster. Requests arriving while the schema is in its old
state get a SQL error and the user gets an "unexpected error". An application
that does not start is preferred over an incomprehensible error.

### Running the migration with a separate command

Something like `fullentegre migrate`. The correct approach in production: it runs
once as a deployment step. Rejected here because the installation is on a single
office computer and the user will not run a command-line step. It needs to run
automatically at startup.

### A single healthcheck endpoint

A single `GET /health` endpoint. It cannot distinguish the two states; during
startup the "up but not ready" state looks the same as "crashed".

### Automatic startup with `init()`

The rationale is in [ADR-0015](0015-manuel-dependency-injection.md): no order
guarantee.

## Consequences

**Upside**

- A schema mismatch is caught before any request is accepted.
- On shutdown, running requests finish; the user does not see half-done work.
- A module's panic does not bring the application down.
- The desktop client can ask whether the backend is ready.

**Cost**

- Shutdown can take up to 15 seconds; during development a restart is slower.
- `recover` swallows a panic; it is written to the log but the application may
  keep running in a faulty state. A panic log has to be monitored as a warning
  ([ADR-0026](0026-gozlemlenebilirlik.md)).
- Because the migration runs at startup, a large schema change delays the
  application's startup.
