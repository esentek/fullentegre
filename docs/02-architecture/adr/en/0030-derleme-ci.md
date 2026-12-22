# ADR-0030 — Build and continuous integration

- **Status:** Accepted
- **Date:** 2026-11-29
- **Decision owner:** Software developer and Claude
- **Decision type:** technical preference
- **Related:** [ADR-0029](0029-test-stratejisi.md), [ADR-0035](0035-api-sozlesmesi.md), [ADR-0036](0036-guvenlik-tabani.md)

## Context

**Continuous integration (CI)**: the moment code is pushed to the repository,
another computer downloads the project from scratch, builds it and runs the
tests. The result is green or red.

It solves three problems:

```
1  Code that works on your machine may not work on someone else's
   (an unpushed file, a dependency installed locally)

2  Running the tests gets forgotten

3  If six months later you change one place and break another,
   CI tells you before you notice
```

The project will be published on GitHub, so GitHub Actions is the natural
choice.

The content of the pipeline is a technical preference; there is no constraint
coming from the business side.

## Decision

### CI pipeline

On every push and every pull request, in order:

| Step | What it does |
|---|---|
| `go vet ./...` | Looks for common mistakes the compiler does not catch |
| `golangci-lint run` | Looks for dangerous code patterns; [ADR-0036](0036-guvenlik-tabani.md) rules are enforced here |
| `go test ./...` | All five levels ([ADR-0029](0029-test-stratejisi.md)) |
| `govulncheck ./...` | Red if there is a library with a known vulnerability |
| `go build ./...` | Does it build |

If one fails, the change is not merged.

**The database tests run in CI.** They require Docker and add 1-2 minutes to
every run. Skipping them was discussed; it was decided to run them — that is the
only thing that proves the SQL actually works, and there is no other contributor
to the project, so speed is not a constraint.

### `golangci-lint` configuration

The machine-enforceable rules of [ADR-0036](0036-guvenlik-tabani.md):

```
gosec       InsecureSkipVerify, weak random number generator,
            SQL concatenation patterns
errcheck    ignored error returns
ineffassign unused assignments
staticcheck general static analysis
```

### Local run

```
scripts/kontrol.ps1
```

The same five commands CI runs, in one file. No `Makefile` is used: `make` is
not installed on Windows, it would be one more dependency. The PowerShell script
runs on the machine out of the box.

### Distribution

Distribution is done with two files:

```
Dockerfile          multi-stage
                    build stage: golang:1.26-alpine
                    run stage: alpine, binary only
                    CGO_ENABLED=0, -ldflags="-s -w"
                    migrations embedded in the binary ([ADR-0017](0017-migration.md))

docker-compose.yml  postgres + backend
                    the same file for development, test and distribution
```

**The Go version is determined by `govulncheck`.** A vulnerability in the Go
standard library is closed only with a new Go version; when `govulncheck` goes
red the solution is to raise the version. For this reason the Go version is not
pinned, it is kept at the lowest version the vulnerability scan requires. The
single source is `go.mod`; the Dockerfile and CI read it.


### Branch strategy

The `main` branch always builds and passes the tests. Work is done on a branch
and merged with a pull request. Even with a single developer, the reason for
opening a pull request is so that CI runs.

## Why not the others

### Not using CI

A single developer, a single machine — running the tests by hand is possible.
The three problems are above. Also, a green CI badge on GitHub shows a technical
person reviewing the project that the tests actually run.

### `Makefile`

Common in the Go world. `make` is not installed on Windows; `choco install make`
or WSL is needed. A tool that does not work on the single developer's machine is
worse than a tool that does not exist at all.

### `Taskfile` (go-task)

Cross-platform and YAML-based. Requires installing a separate binary. For a
five-command script this is too much.

### Skipping the database tests in CI

Separating the fast tests with the `-short` flag. Each run gets 1-2 minutes
shorter. The reason for rejecting it: skipped tests over time end up never
running and the repository layer stays untested.

### A local runner instead of GitHub Actions

Jenkins or a script on one's own machine. It requires operating a separate
server and does not answer the "does it build on another computer" question.

### `dependabot` instead of `govulncheck`

Dependabot opens a pull request for a dependency update. `govulncheck` does a
different job: it looks at whether there is a vulnerability in the functions the
code **actually calls**, not just at the version number. The two can be used
together; `govulncheck` is stronger because it stops the build.

## Consequences

**Upside**

- On every push it is verified that the project builds from scratch.
- It blocks merging a library with a vulnerability.
- Architecture rules ([ADR-0004](0004-modul-siniri.md)) and the API contract
  ([ADR-0035](0035-api-sozlesmesi.md)) are checked automatically.
- The local script runs the same commands as CI; the "it worked on my machine"
  situation is reduced.

**Cost**

- Every pull request waits 3-5 minutes.
- `golangci-lint` can produce false positives; suppression comments can build up
  over time and each has to be reviewed.
- GitHub Actions minutes are limited on the free tier; if the project stays
  private this limit must be taken into account.
- The PowerShell script, on Windows, does not run on Linux. Because CI runs on
  Linux the commands are defined in two places; if one changes the other must be
  updated.
