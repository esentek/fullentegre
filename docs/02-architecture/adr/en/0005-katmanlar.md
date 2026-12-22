# ADR-0005 — Layers and the direction of dependency

- **Status:** Accepted
- **Date:** 2026-11-29
- **Decision-maker:** Software developer
- **Related:** [ADR-0004](0004-modul-siniri.md), [ADR-0006](0006-port-yerlesimi.md), [ADR-0007](0007-zengin-domain.md), [ADR-0040](0040-use-case-yerlesimi.md)

## Context

The module boundary has been drawn ([ADR-0004](0004-modul-siniri.md)): each
bounded context is a folder, its inside closed off with `internal/`. Next comes
how the **inside** of that folder is organized.

There are two established approaches, and the two name the same idea
differently.

```
HEXAGONAL ARCHITECTURE   the application's core sits in the middle,
                         faces the outside world through PORTS,
                         ADAPTERS fulfill the ports

CLEAN ARCHITECTURE       draws the same idea as four nested rings,
                         dependency always flows INWARD
```

The common point is the same in both: the business rule sits innermost and
depends on nothing. Where they differ is the folder names — hexagonal suggests
`ports/` and `adapters/` folders, clean architecture names the rings.

What has to be decided is which names will be used and in which direction the
dependency flows.

## Decision

The project applies **clean architecture based on hexagonal architecture**: the
business rule sits innermost and dependency always flows inward (clean
architecture), and every point that opens to the outside world is thought of as
a port and an adapter that fulfills it (hexagonal). The two do not conflict; one
defines the direction of dependency, the other the manner of contact with the
outside world.

The classic hexagonal layout, however, is **not applied**: folders are not split
into `ports/` and `adapters/`. The port/adapter distinction lives not in folder
names but in the `ROL` comment in the file header (below).

Each module contains four layers:

```
api/              HTTP route table, DTO, routing
application/      use case handlers, outbound port interfaces
domain/           aggregate, value object, business rule
infrastructure/   PostgreSQL, marketplace clients, file system
```

How the inside of the `application/` layer is divided (the `command/` and
`query/` subpackages, file naming, the location of the handler bundle) is in
[ADR-0040](0040-use-case-yerlesimi.md).

Dependency is **inward**:

```
                  +-----------------------------+
                  |         application         |
                  |                             |
  +-------+       |   +---------------------+   |       +------------------+
  |  api  | ----> |   |       domain        |   | <---- |  infrastructure  |
  +-------+       |   +---------------------+   |       +------------------+
                  |                             |
                  +-----------------------------+
```

`api` uses the interface the handlers implement, while `infrastructure`
implements `application`'s outbound port interfaces.

`domain` is inside the `application` box: these two are the core of hexagonal
architecture. The core does not know the outside.

Two firm rules:

1. `domain/` imports nothing. It has no dependency apart from the standard
   library; third-party libraries are forbidden.
2. `application/` imports no infrastructure library. `pgx`, `fiber`, `zap`,
   `gobreaker`, `retryablehttp` do not appear here. It sees only the interfaces
   it defines itself ([ADR-0006](0006-port-yerlesimi.md)).

These two rules are enforced by the import test in `modules/arch_test.go`
([ADR-0004](0004-modul-siniri.md)).

The SOLID principles, especially **dependency inversion**, are the foundation of
this structure in the project: `application/` defines the interface it needs
itself, and `infrastructure/` fulfills it. The high-level layer does not depend
on the low-level one; both depend on the interface.

Folder and file names do not contain the words "port" or "adapter". The
hexagonal mapping lives in the file header comment:

```go
// ROL:     DRIVEN ADAPTER
//          application/order_repository.go'daki Repository
//          outbound port'unu karşılar.
// KALIP:   Adapter (GoF, yapısal)

package postgres
```

## Why not the alternatives

### `ports/` and `adapters/` folders (classic hexagonal)

When a folder name carries an architectural term, what becomes visible is not
what the file does but which category it falls into. You cannot tell what
`ports/order.go` does without opening it; `application/fetch_orders_handler.go`
tells you by its name.

A second problem: the word "port" is used in practice for two different things —
in some layouts the HTTP server sits in the `ports/` folder, that is, in the
sense of a driving adapter rather than an inbound port. This ambiguity leads to
a wrong mapping.

To avoid losing the term entirely there is the comment-line rule: the hexagonal
mapping stays readable but does not disrupt folder navigation.

### Technical-type separation in the form of `handlers/`, `services/`, `models/`

Grouping files by their type rather than by the job they do. Reading one use
case requires walking through three folders, and the direction of dependency is
not visible — nothing stops `models/` from importing `services/`.

### Not separating layers, a single package

Domain and SQL sitting in the same file. Testing the business rule requires the
database, so in practice the business rule is not tested
([ADR-0029](0029-test-stratejisi.md)). The file count drops but every file
carries both rule and query.

## Consequences

**The good**

- The business rule can be tested without a database
  ([ADR-0029](0029-test-stratejisi.md)).
- When a marketplace API changes, only `infrastructure/` changes.
- The import test catches leakage at compile time.

**The cost**

- For a small use case you have to touch four layers; simple record operations
  open too many files.
- The boundary between `domain/` and `application/` is not always obvious; the
  question "which one does this rule belong to" keeps coming up.
