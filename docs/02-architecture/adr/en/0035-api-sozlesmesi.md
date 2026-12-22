# ADR-0035 — API contract and versioning

- **Status:** Accepted
- **Date:** 2026-11-29
- **Decision-maker:** Software developer
- **Related:** [ADR-0025](0025-dogrulama.md), [ADR-0030](0030-derleme-ci.md), [ADR-0034](0034-flutter-mobil.md)

## Context

There are three clients ([ADR-0032](0032-qt-masaustu.md),
[ADR-0033](0033-react-web.md), [ADR-0034](0034-flutter-mobil.md)) and all three
call the same HTTP endpoints.

Two questions: will there be a version number in the endpoint addresses, and
where will the "what is sent to which endpoint" information be written.

## Decision

### Versioning

Endpoints get the `/api/v1` prefix.

```go
v1 := app.Group("/api/v1")
siparisModule.RegisterRoutes(v1)
```

If a breaking change is needed, `/api/v2` is opened and `v1` keeps living for a
while.

The justification is single and concrete: **Flutter.** The app on the phone
cannot be force-updated; if the user does not open the app, the old version stays
in their pocket and keeps calling old endpoints. This problem does not exist on
desktop and web — both can be deployed at the same time.

The cost is nearly zero: adding a group in front of the routes.

### Where the contract lives

`openapi.yaml` is the single source of truth. It is written by hand; every time a
new endpoint is added, one more entry is added.

```yaml
/api/v1/orders/fetch:
  post:
    parameters: [seller_id, marketplace_id]
    responses:
      200: { fetched, ingested, updated, skipped }
      400: { kod, mesaj }
```

It contains no secrets — there are field names and error codes, no API key.

### Conformance test

The biggest risk of a hand-written file is that it diverges from the code. To
close this, a small test runs in CI ([ADR-0030](0030-derleme-ci.md)):

```
Fiber's actually registered route list  <->  the endpoints in openapi.yaml

in code, not in yaml   ->  test fails
in yaml, not in code   ->  test fails
```

About 40 lines. No code generator, annotation or external tool.

The **content** of the file is filled while the code is being written; the
endpoints do not exist yet. What is decided now is the rule itself: every new
endpoint is also written in `openapi.yaml`, and if it is not, CI blocks it.

## Why not the alternatives

### Unversioned endpoints (`/orders/fetch`)

Normally the option to defend: the API is not exposed externally, both server and
client belong to the same person. Versioning bureaucracy seems unnecessary.

The reason for rejection is Flutter alone. If there were no mobile client, this
option would have been chosen.

### Versioning with a header (`Accept: application/vnd.fullentegre.v2`)

Keeps the URL clean and is considered more correct from a REST standpoint. The
cost: trying it from the browser address bar or with `curl` becomes harder, and
which version was called does not show up directly in the log. The URL prefix
makes debugging easier.

### Generating the contract from code (annotation tools such as swaggo)

`openapi.yaml` is produced from comment lines; divergence is impossible.

The reason for rejection: the files in the `api/` layer take long comment blocks
carrying tool syntax, and one more tool setup is required. The conformance test
provides the same guarantee with 40 lines.

### Keeping no contract file

The contract is the code itself; while writing Flutter, you look at the
`FetchOrdersRequest` struct in the `fetch_orders_handler.go` file.

Two problems. You have to go into Go code three times for three clients, and the
possibility of generating part of the client code from `openapi.yaml` is lost.

The "let's decide while writing the code" option was also considered; the content
of the file genuinely cannot be written now. It was solved by separating the
**rule** of the decision from its **content**: the rule now, the content while
the code is being written.

### Writing the endpoints first and then extracting `openapi.yaml` in bulk

Defensible. The cost: writing it retroactively once forty endpoints have piled up
is a tedious job and most likely never done.

### gRPC or GraphQL

gRPC makes the contract mandatory with a `.proto` file and generates client code
— technically stronger. The reason for rejection: it cannot be called directly
from the browser (a proxy layer is needed), and three separate code generation
pipelines would have to be set up for three clients.

GraphQL gives the client the ability to select the fields it wants. In this
project both the clients and the server belong to the same person; there is no
payoff for the flexibility, and there is query complexity and the N+1 problem.

## Consequences

**Upside**

- An old mobile version does not break.
- Three clients look at a single file.
- Divergence between the contract and the code is caught in CI.
- No external tool and no code generator.

**Cost**

- Every new endpoint is written in two places: in the code and in `openapi.yaml`.
- When `v2` is opened, two versions live together for a while; two DTO sets exist
  in the `api/` layer. `application/` and `domain/` are not affected
  ([ADR-0025](0025-dogrulama.md)).
- When `openapi.yaml` is published on GitHub, the endpoint list becomes visible to
  everyone. Because security does not rely on secrecy
  ([ADR-0036](0036-guvenlik-tabani.md)), this was accepted.
- The conformance test compares endpoint addresses, not body schemas. A field
  name change can escape the test.
