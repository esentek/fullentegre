# Use case placement and authorization

- **Date:** 2026-12-02
- **Screen:** none — the internal structure of three modules, the authorization
  wiring, and the contract test
- **OpenSpec change:** none (two finished changes were archived this day)

## What was requested

The previous day the `partners` module had been moved to a new structure: a
handler per use case instead of `application/service.go`, a route table instead
of `api/handler.go`. The request had three parts. First, moving the structs that
hold the handler bundle from the `api/` layer to the `application/` layer.
Second, moving the `identity` and `account` modules to the same structure,
updating the relevant ADRs and `CLAUDE.md`, and archiving the finished OpenSpec
changes. Third, actually enabling the panel permission check, which was defined
but applied to no route.

## What was done

- **Moving the structs was attempted and failed.** The `application` package
  cannot import `command` because `command` already imports `application` — in Go
  this is an import cycle, which the compiler rejects. The bundle stayed inside
  `api/server.go`; the rationale was written into ADR-0040.
- **ADR-0040 was written.** The code contradicted the `Decision` section of
  ADR-0011 (a single-level `Application` struct, a single `application` package).
  The ADR was not fixed in place; a new decision was written, and a note of which
  clause was moved was added to the head of the old one.
- **`identity` and `account` were converted.** `service.go` and `api/handler.go`
  were removed; a handler file per use case and the `command/` and `query/`
  split arrived. The use case bodies sitting inside `identity/module.go` (user
  creation, update, listing, activity) were moved to handlers — the composition
  root now only sets up and wires.
- **The panel permission was enabled.** `RequirePerm` was defined but applied to
  no route: a token was required, the role was not checked. A panel map was set
  up for the four protected endpoint prefixes. Since one endpoint is reached from
  two panels, `RequireAnyPerm` was added.
- **A contract-conformance test was written.** The code's registered route list
  is compared against `openapi.yaml`. While writing it, it emerged that the
  `DELETE /business-partners/{id}` endpoint was not in the contract at all.
- **Four bugs were fixed** (below).
- **Two OpenSpec changes were archived**, their specs merged into the main spec
  tree.

## Bugs fixed

| Bug | Cause |
|---|---|
| Adding a connection returned 500 | In the table the column is `party_id`, in the code `business_partner_id`. The first migration file was fixed by hand **after it had been applied**; since the database counts that version as applied, the fix never ran |
| 500s were not logged anywhere | Because the `WriteError` response wrote itself and returned `nil`, Fiber's `ErrorHandler` was never triggered |
| `?business_partner_id=` did not work | `Serve` binds the body and path parameter, but did not bind the query string |
| The test suite failed randomly | Five packages bring up PostgreSQL via testcontainers at the same time |

The first bug is not from this day's work; it had been broken since the `party` →
`partners` rename and, because the "Connect" button on the desktop opened no
window, it had never been triggered.

## Context and code

| | |
|---|---|
| Context | `Identity & Access` · `Business Partners` · `Sales Platform Accounts` |
| Schema and tables | `account.platform_connections` (column `party_id` → `business_partner_id`, index name) |
| Mechanism | migration · authorization middleware · generic HTTP adapter · testcontainers |

No new aggregate, value object, or domain event was produced; the work changed
the placement and protection of existing behavior.

## Authorization map

The panel permission required per protected endpoint prefix. The map is in the
`guards` table inside `cmd/server/main.go`; when a new protected prefix is added,
a row is added there.

| Endpoint prefix | Required permission |
|---|---|
| `/activity` | `panel.admin` |
| `/users` | `panel.ayarlar` |
| `/business-partners` | `panel.musteri` |
| `/connections` | `panel.ayarlar` **or** `panel.musteri` |

The reason for the last row: the API connection is managed from both the "Company
Information" and the "Add Customer" screens. If it is bound to a single
permission, one of the screens stops working.

The result measured per role:

| Role | `/activity` | `/users` | `/business-partners` | `/connections` |
|---|---|---|---|---|
| admin (exempt) | 200 | 200 | 200 | 200 |
| yonetici | 403 | 200 | 200 | 200 |
| kargo_hazirlama | 403 | 403 | 200 | 200 |
| depo | 403 | 403 | 403 | 403 |

## Applied decisions

- [ADR-0040](../../../02-architecture/adr/en/0040-use-case-yerlesimi.md) use case
  placement, the `command/` and `query/` split — **written this day**
- [ADR-0011](../../../02-architecture/adr/en/0011-mediator-yok.md) the handler
  bundle clause was moved to ADR-0040; the mediator decision stands
- [ADR-0038](../../../02-architecture/adr/en/0038-yetkilendirme-modeli.md)
  panel-level authorization, admin exemption
- [ADR-0036](../../../02-architecture/adr/en/0036-guvenlik-tabani.md) rule 5:
  authorization is checked on the server
- [ADR-0035](../../../02-architecture/adr/en/0035-api-sozlesmesi.md) the
  conformance test was written; every endpoint is in `openapi.yaml`
- [ADR-0024](../../../02-architecture/adr/en/0024-hata-yonetimi.md) an unexpected
  error is logged, an expected error is not
- [ADR-0006](../../../02-architecture/adr/en/0006-port-yerlesimi.md) the outbound
  port is in `application/`, the inbound port is a single generic `Handler[I,O]`
- [ADR-0015](../../../02-architecture/adr/en/0015-manuel-dependency-injection.md)
  manual wiring; `newModuleSet` + `registerRoutes`
- [ADR-0017](../../../02-architecture/adr/en/0017-migration.md) the column-name
  fix via a new migration, without changing the applied file
- [ADR-0029](../../../02-architecture/adr/en/0029-test-stratejisi.md) unit and
  integration tests
- [ADR-0030](../../../02-architecture/adr/en/0030-derleme-ci.md) the CI test run
  was serialized with `-p 1`
- [ADR-0037](../../../02-architecture/adr/en/0037-kod-ve-belge-dili.md) `taraf` →
  `iş ortağı` in `openapi.yaml` and the archived specs
