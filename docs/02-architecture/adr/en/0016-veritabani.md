# ADR-0016 — Database and schema separation

- **Status:** Accepted
- **Date:** 2026-11-29
- **Decision owner:** Software developer and Claude
- **Decision type:** technical preference
- **Changed clause:** Schema list → [ADR-0041](0041-katalog-kalem-modeli.md).
  The `inventory` schema is **not created** (Inventory lives inside Catalog) and
  instead of `catalog.products` there is `catalog.items`. The example list below
  keeps the old names; the body is not corrected. **This ADR's decision —
  PostgreSQL + pgx, a separate schema per module, no cross-schema `SELECT`, no
  ORM — remains in force.**
- **Related:** [ADR-0002](0002-moduler-monolit.md), [ADR-0004](0004-modul-siniri.md), [ADR-0017](0017-migration.md), [ADR-0041](0041-katalog-kalem-modeli.md)

## Context

In the modular monolith ([ADR-0002](0002-moduler-monolit.md)) the code boundary
was drawn with `internal/` ([ADR-0004](0004-modul-siniri.md)). If there is no
counterpart on the database side, the boundary stays half-drawn: the Order
module's SQL can read the `stok_hareketleri` table and the compiler cannot see
it.

Separating with table name prefixes (`siparis_`, `stok_`) is possible, but that
is a naming habit, not a technical boundary: when a `JOIN` combines two modules'
tables, nothing warns you.

## Decision

PostgreSQL and the `pgx` driver. No ORM is used; SQL is written by hand.

**A separate schema per module.**

```
orders.orders         orders.outbox      orders.processed_events
inventory.stocks      inventory.outbox   inventory.processed_events
catalog.products      catalog.product_history
listing.listings      listing.listing_history
partners.customers
...
```

Each module reads and writes only its own schema. No `SELECT` is issued against
another schema. If another module's data is needed, a gateway
([ADR-0012](0012-gateway.md)) or an event ([ADR-0013](0013-event-bus.md)) is
used.

**The application's database user has restricted privileges**, not `SUPERUSER`
([ADR-0036](0036-guvenlik-tabani.md)).

**Every query takes a seller identity.** No query is written that works by `id`
alone ([ADR-0036](0036-guvenlik-tabani.md), record ownership).

**SQL is always parameterized.** `$1`, `$2`. User input is not concatenated into
the query text; where parameters are not allowed, such as `ORDER BY`, a `switch`
with a whitelist is used.

## Why not the others

### Single schema (`public`), separation by table name prefix

The least setup work, and reporting queries are easiest. No boundary: a `JOIN`
can combine two modules' tables and nothing prevents it. The module boundary
stays on paper.

### A separate database per module

The strictest separation. The cost is heavy: the number of connection pools
grows, a single backup file cannot be taken ([ADR-0031](0031-yedekleme.md)), and
for cross-module reporting you have to write the join in the application layer.

Schema separation provides most of the same protection with a single database.

### ORM (GORM, ent, sqlc)

GORM works through reflection; the generated SQL is invisible and it clashes
with a rich domain model ([ADR-0007](0007-zengin-domain.md)) — because the
fields are unexported, the ORM demands tags and exported fields in order to
populate them.

`sqlc` is a better option: you write the SQL and Go code is generated. The
reason for rejecting it is that it is one more tool to install and that
conversion code is also needed to map the generated types to the domain types.
The hand-written `rows.Scan` chain is long but visible.

### `database/sql` and `lib/pq`

The standard library interface, more widespread. `pgx` uses the PostgreSQL-
specific protocol directly; it is markedly faster and does less conversion for
`COPY`, `JSONB` and array types. In either case a third-party driver is required
([ADR-0003](0003-go-ve-fiber.md)), so there is no difference in dependency
count.

## Consequences

**Upside**

- The schema name appears in the query; access to another module's table is
  noticed immediately in code review.
- A single database, a single backup file, a single connection pool.
- The SQL is visible; a slow query can be read directly.

**Cost**

- For cross-module reporting the join is written in the application layer.
- The `rows.Scan` chains are long and need manual maintenance; when a field is
  added, several places are updated.
- Schema separation can technically be bypassed — unless the restricted user is
  configured so that it cannot see another schema, the rule again depends on
  code review.

**Left to the code**

- Whether the module boundary is also enforced at the database level by granting
  the database user schema-scoped privileges (`GRANT USAGE ON SCHEMA siparis TO
  ...`). We will start with a single user; if a problem arises it will be split
  up.
