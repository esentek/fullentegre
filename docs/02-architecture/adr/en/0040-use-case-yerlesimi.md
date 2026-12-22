# ADR-0040 — Use case placement: command / query separation

- **Status:** Accepted
- **Date:** 2026-12-02
- **Decision-maker:** Software developer and Claude
- **Decision type:** structural
- **Related:** [ADR-0005](0005-katmanlar.md), [ADR-0006](0006-port-yerlesimi.md), [ADR-0011](0011-mediator-yok.md), [ADR-0015](0015-manuel-dependency-injection.md), [ADR-0025](0025-dogrulama.md)

## Context

[ADR-0011](0011-mediator-yok.md) decided not to use a mediator and a command bus:
handlers are collected in a struct and called directly. **That decision is in
force** — this ADR does not debate it.

What is debated are two secondary details that ADR gave before any code was
written:

```
What ADR-0011 assumed            What emerged once code was written
---------------------            ----------------------------------
a single flat "Application" struct    two levels: Commands + Queries
a single "application" package        application/command + application/query
```

Because the inside of the `application/` layer was not decided before it was
written, three questions stayed open:

1. Which file, with which name, is a use case written in?
2. Are state-changing jobs separated from read-only jobs?
3. In which package does the handler bundle live?

[ADR-0005](0005-katmanlar.md) defined the layers, [ADR-0006](0006-port-yerlesimi.md)
the port placement, [ADR-0015](0015-manuel-dependency-injection.md) the binding.
These three questions are answered in none of them.

## Decision

### 1 · One file, one struct per use case

Every use case lives in its own file. Naming is mandatory:

```
file          <use_case>_handler.go
struct        <UseCase>Handler
constructor   New<UseCase>Handler
request type  <UseCase>Request
```

Example:

```
application/command/create_business_partner_handler.go
    type CreateBusinessPartnerRequest struct { ... }
    type CreateBusinessPartnerHandler struct { repo application.BusinessPartnerRepository }
    func NewCreateBusinessPartnerHandler(repo application.BusinessPartnerRepository) *CreateBusinessPartnerHandler
    func (h *CreateBusinessPartnerHandler) Handle(ctx, req *CreateBusinessPartnerRequest) (*application.BusinessPartnerResponse, error)
```

The `Handle` method implicitly satisfies the generic `httpserver.Handler[I,O]`
interface in [ADR-0006](0006-port-yerlesimi.md); a separate inbound port
interface is not written.

### 2 · `command/` and `query/` separate packages

Two sub-packages under `application/`:

```
application/
  port.go                 outbound port interfaces (ADR-0006)
  response.go             response types shared by the two sides
  command/                STATE CHANGERS  — create, update, delete, deactivate
  query/                  READ-ONLY       — get, list
```

The criterion is single and definite: **if the handler writes to the database,
`command/`; if it only reads, `query/`.**

The only exception is **token operations**: login, token refresh and logout are
under `command/`. Refresh writes no row — it only reads the revocation list and
the user, then produces a new access token. Still, keeping it under `query/`
would be misleading: a new credential comes out, meaning the session state
changes. The rule expands as follows: **producing or revoking a token is a state
change.**

This is only the code-placement side of CQRS. A separate read database, a read
model or an event-fed projection **is not set up**; both packages read the same
table through the same repository.

`port.go` and `response.go` stay at the `application/` root, because both
`command/` and `query/` use them.

Ports do not have to stand in a single file: they can be separated per topic
([ADR-0006](0006-port-yerlesimi.md) already foresees this). For example, in the
identity module the repository contracts are in `port.go`, the password-hashing
contract is in `credential.go`. The rule is this: every file at the root defines
either an outbound port or a shared response type; a use case body is not written
at the root.

### 3 · The handler bundle inside `api/server.go`

The bundle is defined as three structs in the module's `api/` package:

```go
// modules/<ctx>/internal/api/server.go

type Handlers struct {
    Commands Commands
    Queries  Queries
}
type Commands struct { /* *command.XHandler alanlari */ }
type Queries  struct { /* *query.XHandler alanlari  */ }

func Register(router fiber.Router, h Handlers) { /* path -> handler */ }
```

Two justifications:

- **Technical necessity.** The bundle cannot stand in the `application` package.
  The `command/` and `query/` packages import `application` (for `port.go`,
  `response.go`); `application` importing them too means an import cycle in Go
  and the compiler rejects it:

  ```
  imports .../internal/application/command
  imports .../internal/application: import cycle not allowed
  ```

- **Go idiom.** The rule in [ADR-0006](0006-port-yerlesimi.md) applies here too:
  a definition lives in the package that **uses** it. The bundle's only user is
  the route table, and the route table is in `api/`.
  [ADR-0015](0015-manuel-dependency-injection.md) had already written the form
  `api.Register(r, m.orders)`; this is its implemented version.

The file name is not `handler.go` but **`server.go`**: there is no handler in it,
there is a route table. The repeating controller code is in
`pkg/httpserver.Serve` ([ADR-0006](0006-port-yerlesimi.md),
[ADR-0025](0025-dogrulama.md)).

### 4 · The binding place is `module.go`

The repo and the handlers are set up in the module's own composition root:

```go
func New(d Deps) *Module {
    repo := infrastructure.NewBusinessPartnerRepo(d.Pool)
    return &Module{handlers: api.Handlers{
        Commands: api.Commands{CreateBusinessPartner: command.NewCreateBusinessPartnerHandler(repo), ...},
        Queries:  api.Queries{ListCustomers: query.NewListCustomersHandler(repo), ...},
    }}
}
```

`main.go` cannot do this: by Go's rule it cannot import packages under
`internal/` ([ADR-0004](0004-modul-siniri.md)). The two things `main.go` gives
the module are the database pool and the API router.

This also corrects the phrase "every handler is bound by hand in `main.go`" in the
`Consequences` section of [ADR-0011](0011-mediator-yok.md); the one compatible
with [ADR-0015](0015-manuel-dependency-injection.md) is `module.go`.

### The clause this ADR changes

This ADR changes two details of [ADR-0011](0011-mediator-yok.md) regarding the
handler bundle: the bundle being a single-level `Application` struct and all
handlers standing in a single `application` package. ADR-0011's **decision** (a
mediator and a command bus are not used, the handler is called directly) and its
justifications are in force.

## Why not the alternatives

### A single-level `Application` struct, a single `application` package

ADR-0011's assumption. Works in a small context.

Two reasons for rejection. First, readability: in a context with twenty-five use
cases such as Catalog, twenty-five fields are listed in a single list and the
reader cannot see from the file name which one writes to the database and which
one only reads. Second, file size: when the request type, the handler struct, the
constructor and the `Handle` body pile up in the same package, the `application`
package reaches a hundred files and searching within it becomes necessary.

This is not a violation but a preference: the two-level separation is not free
(see the `Cost` clause below) but in return the intent is read from the file path.

### Full CQRS — a separate read model and a separate database

The command side writes to normalized tables, the query side reads from a
separate read schema fed by events.

The reason for rejection: there is no read load in this project. A single company,
a single installation; the largest list is a few thousand rows. In return come
synchronization lag (eventual consistency), a second schema and a projection
worker. Complexity without gain.

What is taken is only the code placement; the data side stays single.

### Putting the bundle in the `application` package

This was the first preference and turned out to be **technically impossible**: an
import cycle (above). The only way to make it possible is to push the `port.go`
and `response.go` files down into a sub-package (`application/port`). The cost is
an import and type-name change in eleven files, plus one more package; the return
is only saying "the bundle stands in `application`." Disproportionate.

In the reference projects (Wild Workouts) the bundle stands inside `app/`, because
there the repository interfaces are in `domain/` and there is no shared port file
at the `app/` root. In our case, by [ADR-0006](0006-port-yerlesimi.md), the port
is at the `application/` root, so that place is not empty.

### Deleting the bundle and giving `Register` parameters

```go
func Register(r fiber.Router,
    create *command.CreateBusinessPartnerHandler,
    update *command.UpdateBusinessPartnerHandler,
    ... yedi parametre )
```

The struct definition appears to be gone. The cost: the signature changes with
every new use case and, when there are two handlers of the same type, the order
getting mixed up can escape the compiler. It also trips over
[ADR-0015](0015-manuel-dependency-injection.md)'s rule "if the parameter count
exceeds six it is reviewed" on the very first use case.

### Moving the route table into `module.go`

The `api/server.go` file disappears entirely, the `g.Post(...)` lines go into
`module.go`; all three structs become unnecessary. A workable option.

The reason for rejection: `module.go` then becomes both the composition root and
a driving adapter, imports Fiber and becomes dependent on HTTP. When a second
driving adapter (a CLI, a queue consumer) is added later, `module.go` has to be
rewritten. A route table in a separate file prevents this, in return for a
three-line type definition.

### A single-method inbound port interface per handler

Such as `CreateBusinessPartnerUseCase`. [ADR-0006](0006-port-yerlesimi.md)
already rejected this; the generic `Handler[I,O]` does the same job with a single
definition. It was re-evaluated here and arrived at the same conclusion: none of
the Go projects examined (GoTurkiye, Emre Savcı, Wild Workouts) define an
interface per handler; in all of them the repository interface is a single piece
at the aggregate level.

## Consequences

**Upside**

- The intent is read from the file path: it is clear from the name of the file
  `application/query/list_customers_handler.go` that it does not write to the
  database.
- The `query/` package imports nothing third-party (measured: only `context`, its
  own `domain` and `application`). The dependency direction is cleanest here.
- If the read side needs to be separated later, the boundary is already drawn;
  giving the `query/` package another port is enough, the `command/` files are
  not touched.
- Because there is a single file per use case, two use cases do not clash in the
  same file.

**Cost**

- The number of files increases: seven use cases, seven files, plus `port.go` and
  `response.go`. In the `partners` module there are ten files under `application/`.
- The bundle stands in the `api/` package; the question "should api list
  application's handlers" is not closed. It was accepted because it is a technical
  necessity.
- Common code cannot be shared between `command/` and `query/`; what needs to be
  shared has to move up to the `application/` root, and that root carries the risk
  of becoming a junk drawer over time.
- The three struct definitions repeat in every module; they cannot be shared,
  because the field types are module-specific.

**Left to the code**

- If a handler both reads and writes (for example "update if it exists, otherwise
  create") it goes into `command/`. No separate rule is written until such a use
  case appears.
- Permission checking (`CheckPermission`) is not an HTTP endpoint but a query
  called by the middleware. It stands under `query/` and the module exposes it as
  a gateway method ([ADR-0012](0012-gateway.md)). If other examples of this
  pattern appear, it will be written separately.
