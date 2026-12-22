# ADR-0003 — Go language and the Fiber web framework

- **Status:** Accepted
- **Date:** 2026-11-29
- **Decision-maker:** Software developer
- **Related:** [ADR-0005](0005-katmanlar.md), [ADR-0011](0011-mediator-yok.md)

## Context

The application is a back-end service: it pulls data from marketplace APIs,
transforms it, writes it to the database, and serves HTTP to its own interfaces.
There are three clients — desktop (Qt), web (React), mobile (Flutter).

The character of the workload is decisive: a large number of concurrent outbound
HTTP calls (seller × marketplace × job type), regularly scheduled background
jobs, a single long-running process.

The choice of language and web framework is the most expensive decision to
reverse; it needs to be justified from the start.

## Decision

Continue with Go and Fiber.

## Why not the alternatives

### C# / .NET

The most mature examples of modular monoliths and DDD are in the C# ecosystem.
But the command bus and decorator pipeline at the center of those examples are
solutions born of C#'s generic capabilities and have no equivalent in Go
([ADR-0011](0011-mediator-yok.md)). Building the same architecture in C# would
have been easy, but the goal is to learn the idiomatic solution in Go.

The technical rationale: in managing concurrent outbound calls, the simplicity
that goroutines provide stays below the amount of code needed to do the same job
with `async/await`. This application makes parallel calls continuously along the
seller × marketplace × job type dimension.

### Java / Spring

Dependency injection runs through a container, and configuration runs through
annotations. The [ADR-0015](0015-manuel-dependency-injection.md) decision goes
in exactly the opposite direction: manual, visible wiring. The structure Spring
brings is larger than this project needs.

### `net/http` instead of Fiber

Since Go 1.22, path-variable routing (`GET /products/{id}`) is in the standard
library. Dropping Fiber would have reduced the number of third-party libraries
in the project to zero apart from `pgx`.

The rationale for choosing Fiber: route registration for ten modules, the
middleware chain, body parsing, and centralized error catching are ready in
Fiber and work together. Building the same structure with `net/http` requires
writing these pieces by hand, and the gain is only in the dependency count.

The dependency risk is kept limited: Fiber is visible only in the `api/` layer
and inside `pkg/httpserver/`; `application/` and `domain/` do not import it
([ADR-0005](0005-katmanlar.md)). If it needs to be replaced, that affects two
folders.

## Consequences

**The good**

- A single static binary, no CGO. Deployment is just copying one file.
- With goroutines and `context`, the poller and the outbox worker are solved
  naturally.
- The standard library covers the security side on its own
  ([ADR-0022](0022-kimlik-bilgisi.md)).

**The cost**

- Fiber does not use the `net/http` interfaces exactly; some middleware from the
  standard library ecosystem does not plug in directly.
- Because Go has no generic methods, a command bus cannot be built
  ([ADR-0011](0011-mediator-yok.md)); handler wiring is done by hand.
