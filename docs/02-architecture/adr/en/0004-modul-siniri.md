# ADR-0004 — Module boundary and the import test

- **Status:** Accepted
- **Date:** 2026-11-29
- **Decision-maker:** Software developer
- **Changed clause:** The folder count and list →
  [ADR-0041](0041-katalog-kalem-modeli.md). `modules/inventory/` is **not
  opened** (Stock is inside Catalog), nine folders rather than ten. The old name
  stands in the tree and examples below; the body is not corrected. **This ADR's
  decision — the module boundary is drawn with `internal/`, enforced by the
  `modules/arch_test.go` import test, no separate `go.mod` — remains in force.**
- **Related:** [ADR-0002](0002-moduler-monolit.md), [ADR-0005](0005-katmanlar.md), [ADR-0016](0016-veritabani.md), [ADR-0041](0041-katalog-kalem-modeli.md)

## Context

The application contains ten bounded contexts, and they live as modules inside a
single program ([ADR-0002](0002-moduler-monolit.md)). This decision is only
meaningful if the modules actually stay separate.

The problem: **if nothing prevents it, they do not stay separate.** When the
person writing the Order module needs stock information, the shortest path is to
call the Stock module's repository directly. The moment that call is written the
two modules are coupled and no one notices, because the program compiles and
runs.

Putting the rule in writing is not enough. If the sentence "modules must not
call each other" sits in a document, it gets violated the moment an urgent job
arrives, and a year later the modules are found tangled together. The boundary
has to be enforced **technically**.

The second problem is the layers. [ADR-0005](0005-katmanlar.md) says the
`domain/` layer must import nothing and the `application/` layer must not see
infrastructure libraries. This too has to be enforced the same way.

## Decision

### Project tree

```
fullentegre/backend/      Go code goes here; desktop/ frontend/ mobil/ are separate trees
  cmd/
    server/
      main.go          composition root — we wire everything here
  pkg/                 infrastructure shared by the modules
    outbox/
    eventbus/
    httpclient/
    ...
  modules/             each bounded context one folder
    order/
      module.go        the ONLY file exposed outward
      migrations/      this module's schema steps
      internal/        NOT ACCESSIBLE FROM OUTSIDE
        api/
        application/
        domain/
        infrastructure/
    inventory/
      ...
    catalog/
      ...
    arch_test.go       import test
```

Ten bounded contexts, ten folders. The inside of each is exactly the same as
`order/`: `module.go`, `migrations/`, and four layers under `internal/`.

What is inside the layers is in [ADR-0005](0005-katmanlar.md).

### What `internal/` does

In Go, `internal` is a special folder name. The rule is:

```
  code inside modules/order/internal/...
  can be imported ONLY by code inside the modules/order/ tree.
```

So if the Stock module writes this line:

```go
import "fullentegre/modules/order/internal/domain"
```

the program **does not compile.** The error comes out as:

```
use of internal package fullentegre/modules/order/internal/domain not allowed
```

This is not an agreement, a comment, or a review rule — it is a rule of the Go
compiler itself. No one needs to remember it, no one needs to check it; a
violation is a compile error.

To answer the question directly: yes, `internal/` exists precisely to say "no
other module may reach in here".

### A single face exposed outward

The only file a module shows the outside world is `module.go`. Other modules and
`main.go` see only it:

```go
// modules/inventory/module.go

type Module struct { /* ... */ }

func NewModule(pool *pgxpool.Pool, bus eventbus.Bus, log *slog.Logger) *Module
func (m *Module) RegisterRoutes(r fiber.Router)
func (m *Module) Reduce(ctx context.Context, sellerID SellerID, barcode Barcode, quantity int) error
```

The repository, handler, and aggregate types inside are not visible from
outside. When a module's internal structure changes, other modules are not
affected, because they never saw them.

Communication between modules is only through two paths: the gateway for
synchronous calls ([ADR-0012](0012-gateway.md)), the outbox for asynchronous
messaging ([ADR-0014](0014-outbox.md)).

### The import test

`internal/` closes off module-to-module access but does not enforce the **layer
rules** ([ADR-0005](0005-katmanlar.md)). Go has no such rule: within the same
module the `domain/` package can import `pgx` and the compiler stays silent.

This is why `modules/arch_test.go` is written. It is an ordinary Go test; using
`go/parser` it reads each file's import list and checks the following:

| Layer | Forbidden import |
|---|---|
| `domain/` | everything except the standard library |
| `application/` | `pgx`, `fiber`, `zap`, `gobreaker`, `retryablehttp`, `prometheus`, `validator` |
| `domain/` and `application/` | another module's `internal/` |

If there is a violation the test goes red and CI blocks the merge
([ADR-0030](0030-derleme-ci.md)).

### A single `go.mod`

No separate `go.mod` is created for each module. One module file, one version
tree.

## Why not the alternatives

### A separate `go.mod` per module

Enforces the boundary in the strictest way: a module can only see another's code
through a published version.

The cost is heavy. Local development needs a `replace` line for each module, the
build context moves to the repo root, and copying all module folders into the
container image becomes mandatory. For ten modules this means ten separate
operations on every dependency update.

The `internal/` rule provides most of the same protection at no cost.

### Naming discipline only, no technical barrier

Writing the rule and not enforcing it. The first problem in the Context section:
the first urgent job that arrives violates it and no one notices.

### A flat folder (`modules/order/domain/`) instead of `internal/`

One folder level less, shorter paths. The moment the word `internal/` is gone,
Go's rule is out of play too: every module can import every module's internal
package and the only protection becomes the import test. The test does not catch
a library someone forgot; the compiler always catches it.

One folder level is a reasonable cost to pay for this protection.

### An architecture-checking tool (a YAML-based linter)

There are tools in Go that define import rules in YAML. A hand-written ~80-line
test does the same job, brings no further dependency, and because the rule
itself is Go code it can be read and debugged.

## Consequences

**The good**

- The compiler enforces the `internal/` rule; no comment or code review needed.
- Layer violations are caught by the test and visible in CI.
- Thanks to the single `go.mod`, dependency updates are in one place.
- When a module's internal structure changes, the others are not affected.

**The cost**

- No code sharing between modules. A shared need has to move up under `pkg/`,
  which carries the risk of `pkg/` becoming a junk drawer over time.
- The import test relies on hand-written rules; if a new library is added,
  adding it to the forbidden list has to be remembered.
- `internal/` lengthens the paths: `modules/order/internal/application/...`
