# ADR-0029 — Test strategy

- **Status:** Accepted
- **Date:** 2026-11-29
- **Decision owner:** Claude
- **Decision type:** technical preference (the use of Docker is a business requirement)
- **Related:** [ADR-0005](0005-katmanlar.md), [ADR-0004](0004-modul-siniri.md), [ADR-0017](0017-migration.md), [ADR-0030](0030-derleme-ci.md)

## Context

In a layered structure ([ADR-0005](0005-katmanlar.md)) each layer's test cost
and value differs. Testing all of them the same way is either too slow or too
shallow.

Tests will certainly be written, but if it is not decided how much to write for
which layer, the tests pile up in the easiest place and the most valuable places
stay empty.

The distribution across levels is a technical preference. The use of Docker, on
the other hand, was set as a business requirement.

## Decision

Five levels.

### 1. Domain test

The most crowded layer. No database, no mock object, fast.

```go
func TestStockCannotGoNegative(t *testing.T) {
    s, _ := domain.NewStock("BARKOD1", 5)
    err := s.Reduce(10)
    if !apperr.IsInvalid(err) {
        t.Fatalf("stok 5 iken 10 düşülebildi")
    }
}
```

Thousands of them run within seconds. The business rule is tested here.

### 2. Application test

Handler test. Ports ([ADR-0006](0006-port-yerlesimi.md)) are satisfied with a
**hand-written stub**.

```go
type stubRepo struct{ saved *domain.Order }

func (s *stubRepo) Save(ctx context.Context, o *domain.Order) error {
    s.saved = o
    return nil
}
```

What is tested is orchestration: was the correct domain method called, was a row
written to the outbox, was the error wrapped correctly.

### 3. Repository test

**Against a real PostgreSQL**, inside Docker, with `testcontainers-go`.

```go
func TestSaveOrder(t *testing.T) {
    db := testdb.Start(t)        // konteyner ayağa kalkar, migration koşar
    defer db.Close()
    ...
}
```

SQL tested against a fake database proves nothing; `ON CONFLICT` behavior, schema
separation and index usage are only seen on a real PostgreSQL.

Each test runs in its own transaction and is rolled back at the end; tests do not
contaminate each other. The schema is built with the production migrations
([ADR-0017](0017-migration.md)) — the test schema and the production schema are
the same.

### 4. End-to-end test

Few in number. The whole stack with an HTTP test server: request → database →
response.

Only critical flows: order ingestion, price submission, stock reduction.

### 5. Architecture test

`modules/arch_test.go` ([ADR-0004](0004-modul-siniri.md)). Enforces the import
rules:

```
domain/      -> if it imports a third party        RED
application/ -> if it imports pgx, fiber, zap       RED
domain/, application/ -> another module's internal  RED
```

Also the API-contract conformance test ([ADR-0035](0035-api-sozlesmesi.md)) runs
at this level.

### Two rules

**Library: only the standard `testing`.** `testify`, `gomock`, `mockery` are not
used. Stubs are written by hand; this is idiomatic in Go, because the interfaces
are small ([ADR-0006](0006-port-yerlesimi.md)) and satisfying them by hand stays
short. The exception is `testcontainers-go`; it is not a validation library but
an infrastructure tool and does not go into the production binary.

**No coverage-percentage target.** Chasing "80% coverage" makes you write
meaningless tests. The rule is: everything that is a business rule is tested,
getters and DTO converters are not.

## Why not the others

### A local test database instead of Docker

This was proposed first: a separate database named `fullentegre_test` on an
installed PostgreSQL, no dependency, no Docker daemon needed.

Rejected: the use of Docker is a business requirement in this project. The
installation behaving the same on every machine, and the same code running in CI
([ADR-0030](0030-derleme-ci.md)) with no extra configuration, is ensured this
way.

### The PostgreSQL service in `docker-compose.yml`

`docker compose up -d` by hand before tests, then the tests. No library
dependency.

The reason for rejecting it: when the step is forgotten the tests go red and the
cause is not understood. `testcontainers-go` starts and removes the container
from the test code itself; there is no step to forget.

### `testify` and `gomock`

`testify/assert` provides readability, `gomock` generates mock objects. Both are
very widespread.

The reason for rejecting them: a hand-written stub reads more clearly than a
generated mock, and what the test expects is visible in the stub's body.
`gomock`'s `EXPECT().Times(1)` chains turn the test into a configuration
language. A test written with the standard `testing` is plain Go code.

### Testing everything end to end

The test closest to reality. Slow — each test requires a database and HTTP — and
when it fails it does not tell you which layer broke.

### Writing no repository test at all

Trying the SQL only by hand. Whether the `ON CONFLICT` expression targets the
right columns and whether idempotency ([ADR-0019](0019-idempotency.md)) actually
works then stays unproven — and these two are where data integrity rests. The
most important clause of this decision is level 3.

## Consequences

**Upside**

- The business-rule test is fast; it can be run continuously while developing.
- SQL is actually tested; idempotency behavior is proven.
- An architecture violation is caught in the build pipeline, not left to code
  review.
- The test schema is built from the same migrations as the production schema.

**Cost**

- The Docker daemon has to be up; if it is off, levels 3 and 4 do not run.
- On the first run the PostgreSQL image is downloaded (about 1 minute), then it
  is cached.
- Hand-written stubs are updated by hand when a port signature changes.
- Starting a container adds time for each test package; it is reduced by sharing
  a single container per package.
