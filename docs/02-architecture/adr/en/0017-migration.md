# ADR-0017 — Database migration

- **Status:** Accepted
- **Date:** 2026-11-29
- **Decision owner:** Software developer and Claude
- **Decision type:** technical preference
- **Related:** [ADR-0016](0016-veritabani.md), [ADR-0030](0030-derleme-ci.md)

## Context

A **migration** is an ordered set of steps that change the database schema. A
new table, a new column, an index. Each step is a file, the files are numbered,
and the order matters.

What is needed: being sure, when the application starts, that the schema is at
the expected version. Running `CREATE TABLE` by hand on the development machine
is not enough; on another installation it is not known which steps have been
applied.

## Decision

The `golang-migrate/migrate` library, with an `embed.FS` source.

```go
//go:embed migrations/*.sql
var migrationsFS embed.FS
```

Migration files are embedded into the binary at build time. At runtime no file
is read from outside — the single-file distribution
([ADR-0003](0003-go-ve-fiber.md)) is preserved.

**A `migrations/` folder per module.**

```
modules/siparis/migrations/0001_siparisler.up.sql
modules/siparis/migrations/0001_siparisler.down.sql
modules/stok/migrations/0001_stoklar.up.sql
```

Each module builds its own schema ([ADR-0016](0016-veritabani.md)) with its own
migrations. The applied steps are kept in the `schema_migrations` table; the
same step is not applied twice.

Migrations run at application startup, before the HTTP server starts. If one
fails, the application does not start.

## Why not the others

### Writing our own migration runner

About 80 lines: read the files in `embed.FS`, find the highest number in the
`schema_migrations` table, apply the following ones in order.

Discussed and rejected. The reason is two edge cases:

**Dirty state.** If a migration blows up halfway, the database is at neither the
old nor the new version. `golang-migrate` marks this with a `dirty` flag and on
the next startup stops the application and demands manual intervention. If our
own runner does not notice this state, on the next startup it tries to apply the
same migration from the beginning and produces a second error.

**Concurrent running.** If two processes start at the same time, both try to
apply the migration. `golang-migrate` takes a database lock. In a single process
there is no such problem, but it can show up when test containers run in
parallel in CI ([ADR-0029](0029-test-stratejisi.md)).

Having these two cases handled correctly is worth more than the 80 lines saved.
The library is used behind a thin wrapper of about 45 lines; apart from wiring
up the `embed.FS` source and putting the error message into Turkish, there is
nothing left to do.

### Other tools such as Atlas, goose, dbmate

Atlas generates the schema diff automatically — powerful, but it requires
installing a separate binary and the generated diff has to be reviewed. goose
and dbmate are close to `golang-migrate`; they have no clear advantage, and
`golang-migrate` is more widespread.

### The ORM's automatic schema synchronization (`AutoMigrate`)

GORM's `AutoMigrate` feature. No ORM is used ([ADR-0016](0016-veritabani.md))
and even if one were, it would be rejected: automatic synchronization performs
destructive operations such as dropping a column and changing a type in an
unpredictable way.

### Running SQL by hand

Which step was applied goes unrecorded; on a second installation the schema diff
cannot be found and you have to remember which `ALTER TABLE` was run.

## Consequences

**Upside**

- The schema version is recorded in the `schema_migrations` table; which step
  was applied is known.
- The single-file distribution is preserved; the migration files are inside the
  binary.
- A folder per module keeps the module boundary on the migration side too.
- The tests run the same migrations; the test schema is the same as the
  production schema ([ADR-0029](0029-test-stratejisi.md)).

**Cost**

- One more third-party library. Since it is not security-related, it does not
  violate the library rule ([ADR-0003](0003-go-ve-fiber.md)).
- Once a migration file is written it **cannot be changed**; to correct an
  applied step you have to write a new step.
- `down` files are written but are rarely used in practice; rolling back is
  usually done by restoring from a backup ([ADR-0031](0031-yedekleme.md)).
