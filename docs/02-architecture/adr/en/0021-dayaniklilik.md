# ADR-0021 — Resilience of external calls

- **Status:** Accepted
- **Date:** 2026-11-29
- **Decision owner:** Software developer
- **Related:** [ADR-0005](0005-katmanlar.md), [ADR-0023](0023-senkronizasyon.md), [ADR-0028](0028-yapilandirma.md)

## Context

The application is constantly making requests to external systems: the APIs of
five marketplaces, the XML feeds of many suppliers, the carrier's service. All
of them slow down, return errors, and apply rate limits.

Four mechanisms are needed:

| Mechanism | Which problem it solves |
|---|---|
| Timeout | A server that does not answer holds the goroutine forever |
| Retry | A transient error (network outage, 503) brings down the whole round |
| Circuit breaker | Continuing to call a marketplace that is down wastes time |
| Rate limit | The marketplace says "you sent too many requests" and restricts the account |

## Decision

| Mechanism | Tool |
|---|---|
| Timeout | `context.WithTimeout` (standard library) |
| Retry | `hashicorp/go-retryablehttp` (backoff + random jitter) |
| Circuit breaker | `sony/gobreaker/v2` |
| Rate limit | `golang.org/x/time/rate` |

**The circuit breaker and rate limit work per key.**

```
key  =  "<source>:<seller>"

examples:  "trendyol:satici7"   "hepsiburada:satici7"   "tedarikciXYZ:-"
```

Rationale: the rate limit Trendyol applies for one seller does not affect
another seller. A single global limit either slows all of them down
needlessly or protects none of them. The same logic holds for the circuit
breaker — if one seller's account is restricted, the other's calls must not be
blocked.

**Placement: `pkg/httpclient/` and `infrastructure/`.**

```
pkg/httpclient/        timeout, retry, circuit breaker, rate limit
                       per key, DOES NOT KNOW the marketplace name

infrastructure/        the marketplace client uses this client

application/           sees only the PORT ([ADR-0006](0006-port-yerlesimi.md))
                       DOES NOT import retryablehttp, gobreaker
```

This rule is critical. When retry and circuit breaker enter the handler layer,
`application/` becomes dependent on infrastructure and a mock HTTP server is
needed to test the handler. The import test ([ADR-0004](0004-modul-siniri.md))
prevents this at build time.

**Settings are in `config.yaml`** ([ADR-0028](0028-yapilandirma.md)). The
marketplace name does not appear in the code:

```yaml
httpclient:
  varsayilan:
    zaman_asimi: 30s
    tekrar_sayisi: 3
  kaynaklar:
    trendyol:
      istek_saniye: 10
      devre_esigi: 5
```

**Context propagation:** `ctx` passes through every layer and is carried all the
way to the external call. Cancellation and timeout work across the whole chain.
The transaction object is not carried inside `ctx`; it is passed explicitly as a
parameter ([ADR-0014](0014-outbox.md)).

## Why not the others

### Writing all four ourselves

Each is 50-80 lines: a token bucket with `time` and `sync`, a circuit breaker
with a counter, a retry loop with backoff. The project would be left with no
third-party library apart from `pgx`.

Discussed and rejected. The library rule covers only security and encryption
([ADR-0022](0022-kimlik-bilgisi.md)); in this area a ready-made library is used.
The gain of writing our own is aesthetic, the cost is the tested edge cases of
the ready-made libraries — especially the circuit breaker's half-open state and
the retry's random jitter computation.

### A single global rate limit

A single `rate.Limiter`. The least code. Since five marketplaces and N suppliers
drink from one bucket, either all of them slow down needlessly or the per-
marketplace limit is exceeded.

### Keeping retry and circuit breaker inside the handler

The `application/` layer holding a `retryablehttp.Client`. Fewer files, less
abstraction. The layer becomes dependent on infrastructure and the handler unit
test requires HTTP. The placement rule in the decision exists exactly to prevent
this.

### Providing resilience with an external layer

Using a reverse proxy or a service mesh. In a single-process, single-machine
application, operating a separate component is pointless; also, the rate limit
being per key requires in-application information (which seller) and the proxy
does not have this information.

## Consequences

**Upside**

- If one marketplace goes down the others keep working.
- Rate-limit overruns do not happen; changing a setting does not require
  compiling code.
- `application/` and `domain/` never see these libraries.
- The marketplace name is not in the code; adding a new marketplace means adding
  a line to `config.yaml`.

**Cost**

- Four third-party libraries.
- Per-key management holds an object per key in memory; as the number of sellers
  and sources grows, this grows.
- Calls made while the circuit breaker is open return an error; the caller has
  to treat this as "try later", not "system error".
- Retry can make a non-idempotent call twice. For write calls to a marketplace
  this requires care.

**Left to the code**

- For **write** calls to a marketplace, whether retry is safe is to be verified
  separately for each endpoint. For read calls there is no problem.
