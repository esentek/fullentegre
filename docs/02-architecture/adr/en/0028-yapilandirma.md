# ADR-0028 — Configuration

- **Status:** Accepted
- **Date:** 2026-11-29
- **Decision owner:** Software developer
- **Related:** [ADR-0021](0021-dayaniklilik.md), [ADR-0022](0022-kimlik-bilgisi.md), [ADR-0023](0023-senkronizasyon.md)

## Context

There are three kinds of value that need setting and the three belong in
different places:

```
SECRET               DB password, JWT signing key, encryption key
                     installation-specific, must never be in the repo

BEHAVIOR SETTING     sync intervals, timeout durations,
                     rate limits, circuit-breaker thresholds
                     has a default, can vary per installation

BUSINESS SETTING     supplier pull interval, profit-margin rules
                     the user changes it from the panel
```

Putting all three in the same place breaks each one: secrets get into the repo,
behavior settings are not versioned, or the application has to be restarted for
user settings.

## Decision

Three sources, a clear separation:

```
.env            SECRETS
                DB_PASSWORD · JWT_SECRET · SMTP_PASSWORD · ENCRYPTION_KEY
                in .gitignore · alongside it .env.example (values empty)

config.yaml     BEHAVIOR SETTINGS
                in the repo · contains no secret · readable

DB              BUSINESS SETTINGS
                changed from the panel
```

Reading is done with `spf13/viper`, inside `pkg/config/`. Priority order:

```
environment variable  >  config.yaml  >  default written in code
```

The environment variable is at the top, because changing a single value at
installation should not require editing a file.

`config.yaml` example:

```yaml
server:
  port: 8080
  shutdown_timeout: 15s

database:
  host: localhost
  port: 5432
  name: fullentegre
  max_connections: 20

sync:
  open_orders: 10s
  closed_orders: 60s
  claims: 60s
  products_listings: 1h

httpclient:
  default:
    timeout: 30s
    retries: 3
  sources:
    trendyol:
      requests_per_second: 10
      breaker_threshold: 5
    hepsiburada:
      requests_per_second: 5
      breaker_threshold: 5

log:
  level: info
```

**Configuration is read once in `main.go`** and the values are passed to the
modules as parameters ([ADR-0015](0015-manuel-dependency-injection.md)). No
module imports `viper`; `domain/` and `application/` do not even see the
configuration object — they only receive the value they need.

**A missing or invalid setting errors at startup.** If a required field is
empty, the application does not start ([ADR-0027](0027-yasam-dongusu.md)); there
is no runtime surprise of "this setting was not there".

**No secret is written to `config.yaml`.** Because the file is in the repo, this
rule is technically necessary too; `.env.example` lists the secret names, not
the values.

### Why the sync intervals are here

The marketplace sync intervals ([ADR-0023](0023-senkronizasyon.md)) are inside
`config.yaml`, not in the panel: the user should not have to set this number. If
a "developer settings" screen is added later, it reads this file.

The supplier interval is separate; it is in the DB and set from the panel,
because it really varies per supplier.

## Why not the others

### Putting everything in `.env`

Common in small projects: the sync interval and the rate limit too, each a line
in `.env`.

Two problems. The first is nested structure: expressing a tree like
`httpclient.sources.trendyol.requests_per_second` with flat environment
variables produces unreadable names like
`HTTPCLIENT_SOURCES_TRENDYOL_REQUESTS_PER_SECOND`. The second is versioning:
behavior settings should be in the repo so that a change shows up in the git
history, but `.env` cannot be in the repo because it contains secrets.

### Putting everything in `config.yaml`

A single file, nested structure possible. Secrets are forced to be in the repo —
unacceptable ([ADR-0022](0022-kimlik-bilgisi.md)).

Putting `config.yaml` in `.gitignore` is not a solution either: then behavior
settings are not versioned and on a new installation it is not known which
settings exist.

### Constants written in code

`const PollInterval = 10 * time.Second`. The simplest. Changing it requires
compiling. A line like `const claimsEvery = 6` also buries the information
"returns are synced every 60 seconds" inside the code and makes it unreadable.

It stays in code as a default value; not as the single source.

### Keeping configuration in the database

It would be settable from the panel. Settings that have to be read at startup
(the database connection) cannot, by definition, be read from the database.
Business settings are in the DB, infrastructure settings in the file.

### Standard library instead of `viper`

The same job can be done with `os.Getenv` and `encoding/json` — if JSON is used
instead of YAML, the standard library is enough.

The reason for choosing `viper`: it does the job of merging three sources
(environment variable, file, default) by priority order out of the box. If
written by hand, each field needs a three-level check chain and skipping a field
silently produces a zero value.

The reason YAML is preferred over JSON is comment support: it is possible to
write inside the file why a setting has that value.

## Consequences

**Upside**

- Secret and setting are separate from each other; `config.yaml` sits safely in
  the repo.
- A behavior change shows up in the git history.
- Adding a new marketplace means adding a block to `config.yaml`; the
  marketplace name does not appear in the code
  ([ADR-0021](0021-dayaniklilik.md)).
- A missing setting is caught at startup.

**Cost**

- Two files and environment variables — to understand which value a setting
  takes you have to look in three places. `pkg/config/` eases this by logging
  the effective values at startup (secrets masked).
- `viper` is one more dependency and its package tree is not small.
- Because `config.yaml` is in the repo, every installation starts with the same
  file; installation-specific changes are either moved to an environment
  variable or the file is changed locally and stays dirty in git.
