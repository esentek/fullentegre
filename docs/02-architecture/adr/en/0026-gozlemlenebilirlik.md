# ADR-0026 — Observability

- **Status:** Accepted
- **Date:** 2026-11-29
- **Decision owner:** Software developer
- **Related:** [ADR-0021](0021-dayaniklilik.md), [ADR-0024](0024-hata-yonetimi.md), [ADR-0036](0036-guvenlik-tabani.md)

## Context

The application runs on a single office computer, next to the user. When
"orders were not pulled" is said, there has to be a way to find the cause: did
the marketplace return an error, is the credential wrong, is the rate limit in
effect, or did the sync not run at all?

Background jobs run where the user cannot see them
([ADR-0018](0018-outbox-iscisi.md), [ADR-0023](0023-senkronizasyon.md)). If a
sync round silently stops, nobody notices; this has to be made visible.

## Decision

Three separate tools, three separate questions:

| Tool | The question it answers | Placement |
|---|---|---|
| Structured log (zap) | What happened | `pkg/log/` |
| Metric (Prometheus) | How much, how often | `pkg/metrics/` |
| Tracing (OpenTelemetry) | Which steps a request went through, where it slowed down | `pkg/tracing/` |

**Log: `zap`.** Structured, meaning each line is made of fields:

```go
log.Error("marketplace pull error",
    "kaynak", "trendyol", "satici", saticiID, "hata", err)
```

Logging is done only in the `api/` layer and at the end of background jobs'
rounds, once ([ADR-0024](0024-hata-yonetimi.md)). `domain/` and `application/`
do not log; the import test enforces this.

**No secret is logged.** API key, token, password are not written to the log;
where they must be written, they are masked
([ADR-0036](0036-guvenlik-tabani.md), rule 26).

**Metric: `prometheus/client_golang`.** Served as text at the `/metrics`
endpoint, Grafana reads from there. The metrics kept in the first release:

```
istek_suresi_saniye{yol,yontem,durum}     histogram
pazaryeri_cagri_toplam{kaynak,sonuc}      counter
pazaryeri_cagri_suresi{kaynak}            histogram
outbox_bekleyen_satir                     gauge
devre_kesici_durum{anahtar}               gauge
senkron_son_basarili_zaman{kaynak}        gauge
```

The last metric is the most important: [ADR-0023](0023-senkronizasyon.md)'s
greatest risk is silent failure, and this metric makes it visible.

**Tracing: OpenTelemetry.** Following a request across layers and external
calls. Carried across the whole `ctx` chain
([ADR-0021](0021-dayaniklilik.md)).

### Non-functional requirements

This ADR together with [ADR-0021](0021-dayaniklilik.md),
[ADR-0027](0027-yasam-dongusu.md), [ADR-0028](0028-yapilandirma.md) covers the
following list. All will be implemented and none will enter `domain/` or
`application/`:

| Requirement | ADR |
|---|---|
| Structured log | this ADR |
| Metric and visualization | this ADR |
| Request-duration metric | this ADR |
| Distributed tracing | this ADR |
| Graceful shutdown | [ADR-0027](0027-yasam-dongusu.md) |
| Healthcheck | [ADR-0027](0027-yasam-dongusu.md) |
| Environment variable and file configuration | [ADR-0028](0028-yapilandirma.md) |
| Timeout | [ADR-0021](0021-dayaniklilik.md) |
| HTTP client | [ADR-0021](0021-dayaniklilik.md) |
| Context propagation | [ADR-0021](0021-dayaniklilik.md) |
| HTTP retry | [ADR-0021](0021-dayaniklilik.md) |
| Circuit breaker | [ADR-0021](0021-dayaniklilik.md) |
| Rate limit | [ADR-0021](0021-dayaniklilik.md) |

## Why not the others

### `log/slog` instead of `zap`

`log/slog` has been in the standard library since Go 1.21 and does the same
structured-log job. It would be one fewer dependency.

The reason for staying with `zap` is twofold: it is a tool widely used in
production, and it offers capabilities such as sampling and multiple output
targets out of the box. The library rule
([ADR-0022](0022-kimlik-bilgisi.md)) covers only security and encryption; this
area is free.

If the decision is revisited, the cost is low: log calls are behind `pkg/log/`,
`zap` appears only there.

### Writing the Prometheus client ourselves

Prometheus is not a library, it is a text format. Keeping the counters in memory
with `sync/atomic` and printing these lines at the `/metrics` endpoint is enough:

```
pazaryeri_cagri_toplam{kaynak="trendyol"} 1423
istek_suresi_saniye_bucket{le="0.1"} 980
```

Counters and gauges are easy. The hard part is the histogram — splitting
durations into buckets, producing the `le` labels correctly, keeping the sums
consistent. A mistake here silently shows the graphs wrong and nobody notices.
That risk is not taken for about 150 lines of code.

Grafana is already an external tool; not a Go dependency.

### Dropping OpenTelemetry

In a single-process application the value of distributed tracing is limited: a
request stays in a single process, an inter-module call is a direct function
call ([ADR-0012](0012-gateway.md)). The duration of external HTTP calls can also
be seen from the metrics.

It is still added, because a sync round walks the five marketplaces in sequence
([ADR-0023](0023-senkronizasyon.md)) and which step it slowed down at cannot be
read from a metric.

Tracing is the heaviest dependency; the package tree is large. It is left for
last in the ordering; log and metric are written first.

### An external log collector (Loki, ELK)

Sending logs to a central place. In an application running on a single machine,
reading the log from the file is enough. It requires operating and backing up a
separate service.

### A hosted APM service

A monthly fee, and data going outside. The application carries seller data; it
must not go out.

## Consequences

**Upside**

- An "orders were not pulled" complaint can be answered from the log and the
  metric.
- The `senkron_son_basarili_zaman` metric makes silent failure visible.
- All three are under `pkg/`; `domain/` and `application/` see none of them.

**Cost**

- Three separate tools, three separate configurations. The OpenTelemetry package
  tree is large.
- The Grafana and Prometheus servers require separate installation; even though
  the application is a single-file distribution, the observability stack is not.
- The log file grows; a rotation setting is needed.
- The seller identity is not used in metric labels — if it were, the label-
  combination count (cardinality) explodes and Prometheus slows down. Per-seller
  detail is not in the metric, it is in the log.
