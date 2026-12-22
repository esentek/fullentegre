# ADR-0023 — Synchronization strategy

- **Status:** Accepted
- **Date:** 2026-11-29
- **Decision owner:** Software developer
- **Related:** [ADR-0019](0019-idempotency.md), [ADR-0020](0020-urun-ve-ilan-gecmisi.md), [ADR-0021](0021-dayaniklilik.md), [ADR-0028](0028-yapilandirma.md)

## Context

If the rule for pulling data from the marketplace and the dropshipping supplier
is not set, each adapter writes it however it sees fit: one uses 200-item pages
and a 20-page limit, one 50-item pages and a 1000-record limit, one a one-week
date window, one fourteen days. All different and none based on a written rule.

Each marketplace's API also behaves differently — the page-size limit, the sort
parameter and the date filter are not the same. If the rule is left to the
adapter, these differences turn into the rule.

Without a rule, data loss comes from three places:

**1. A hard upper limit.** When 4000 is exceeded it cuts off silently, not even
a log. Because it is sorted DESC, the cut-off records are the least recently
changed — that is, exactly the forgotten, stuck orders.

**2. DESC and offset pagination.** Walking 20 pages takes seconds. If a package
changes in that time, it jumps to the front of the order, an unread record
shifts one page forward, and is never read.

**3. No "where did I leave off" record.** If the application stays down for a
day, at startup only what fits in the window comes. The rest is never seen
again, because nobody keeps track of "I did not confirm this".

## Decision

### Which job, how often

| Job | Interval | Window |
|---|---|---|
| Open order list | 10 s | active statuses |
| Closed order list | 60 s | since the date of our oldest **open** order |
| Return / cancellation request | 60 s | — |
| Product and listing sync | 1 h | deviation detection ([ADR-0020](0020-urun-ve-ilan-gecmisi.md)) |
| Supplier XML | per company | a full snapshot |

The marketplace intervals are in `config.yaml`
([ADR-0028](0028-yapilandirma.md)), not shown in the panel. The supplier
interval is in the DB and set from the panel — because it really varies per
supplier, whereas the marketplace interval is not something the user should have
to care about.

### Open and closed orders

The distinction rests on a single question: **can its status still change?**

```
OPEN    Created · Picking · Invoiced · ReadyToShip
        AtCollectionPoint (waiting at a PUDO)
        Shipped (in transit — may be delivered, may also come back)

CLOSED  Delivered · Cancelled · Returned · UnSupplied · UnPacked
```

These statuses are Trendyol's. Each marketplace has its own names; the adapter
maps them to one of these two sets. The domain knows only one thing: open or
closed.

### Closed order window

Closed orders are pulled **once** — in the round they close. Then they are never
asked for again.

```
1  look at our own DB: what is the date of our oldest OPEN order?   -> 15 February
2  ask the marketplace: "give me the ones that closed since 15 February"
3  walk the pages to the end — it fits because the window is small
4  if an open order remains that we did not see in the response,
   ask for ONLY those one by one by ID
```

The window is not a made-up number like "1 week" or "4000 records"; it is tied
to the oldest open order we have. If we have no open order, the request does not
even go out.

The guarantee in one sentence: **an order stays open until we see it close.
Because the window derives from open orders, an order we have not seen cannot
drop out of the window.**

Even if the application stays down for three days there is no loss, because the
window is tied to our open order, not to the calendar.

### The rule for one pull round

Every adapter follows these six rules:

```
1  The window is not status but CHANGE TIME
   ask for what changed since son_senkron + a 5-min overlap margin
   The margin has no cost: by [ADR-0019], reprocessing is harmless

2  Sort ASC (oldest to newest). DESC FORBIDDEN
   A new change is appended at the end, it cannot push an unread record forward

3  Progress is written PAGE BY PAGE, not at the end of the round
   If page 7 blows up, son_senkron stays at page 6, the next round continues from there

4  NO hard page limit. Termination condition: returned records < page size
   There is a very high ceiling as an infinite-loop guard, but hitting it
   IS NOT PASSED OVER SILENTLY — it logs an ERROR

5  Reconciliation IN REVERSE
   No scanning the marketplace's entire history; the window derives from our own data

6  Gap recovery
   If son_senkron is very old it does not try to pull everything in one round;
   it splits into 1-day slices and records each slice separately
```

### Scheduler

`time.Ticker` and a goroutine, `pkg/scheduler/`. At startup it runs once
immediately, then repeats at the interval. Each round is wrapped with `recover`;
a panic in one round does not bring the scheduler down. An error does not stop
the round, it continues in the next round.

**ROL:** `DRIVING ADAPTER` — drives the application without waiting for a
request from outside.

Targets are read from the DB each round (active accounts). Adding a seller from
the panel does not require a restart.

## Why not the others

### Fixed round with counter-based thinning

```go
const claimsEvery = 6     // ~60 sn
const backfillEvery = 180 // ~30 dk
```

The frequency is fixed in code. Changing it requires compiling. Also, the
`tick % 6` expression hides the intent; the fact that "returns every 60 seconds"
is not kept somewhere readable.

This ADR moves the interval into `config.yaml` but **keeps the fixed-round
idea** — triggering each source on the marketplace side according to its own
`son_senkron` timestamp was discussed and found unnecessary.

### A per seller × marketplace × job-type interval table

Suggested at one point, withdrawn. Each row's own interval sits in the DB and is
set from the panel. The rationale was: rate limits differ, the user may want to
adjust.

The reason for rejecting it: this decision is not the user's job. Deciding the
pull interval per seller is not a business decision but a technical setting;
expecting such a choice from the user makes them responsible for a matter they
are not interested in at all. If a "developer settings" screen is added later,
`config.yaml` can be read from there.

### DESC sorting

The current code does this and it is the source of problem 2. Because the most
recently changed comes first, it fits the "catch what changed recently"
intuition, but together with offset pagination it skips data.

Not to be confused with the panel's sorting: the panel reads from our own
database with `ORDER BY siparis_tarihi DESC`, the newest order on top. The pull
sort only tells the API "which page to start from"; after writing to the DB it
has no effect.

### A marketplace webhook

The marketplace notifying us. Delay would drop to zero. The reason for rejecting
it: the application is on a single office computer and has no externally
reachable address. Also, a webhook gives no delivery guarantee; a polling
fallback is still needed.

If the application is later moved to an externally exposed address it will be
reconsidered; in that case the webhook becomes an **inbound** path and this
ADR's polling rules stay as a fallback.

### A full snapshot (pulling everything every round)

Done for the supplier XML and correct there: the XML feed already gives the full
list, and a product not in the XML is set to passive. Doing the same on the
order side is impossible; the marketplace's history is too large.

## Consequences

**Upside**

- All three sources of data loss are closed off.
- Even if the application stays down for days, open orders are not lost.
- Because the window derives from our own data, the query does not grow as the
  marketplace's history grows.
- When the page limit is hit it is not passed over silently.

**Cost**

- The `son_senkron` timestamp has to be kept; if this timestamp is corrupted for
  a source, gap recovery kicks in and starts a large pull round.
- Because of the overlap margin the same record is often processed twice;
  without idempotency this is unacceptable ([ADR-0019](0019-idempotency.md)).
- Keeping the "open" set broad keeps the closed-order window long. A single
  stuck order can pull the window months back.

**Left to the code**

- Whether the `UnDelivered` (could not be delivered) status is open or closed.
  If the carrier retries it becomes `Delivered`, if not `Returned` — so it can
  change, in which case it should count as open. To be verified from the
  Trendyol documentation. When unsure, count it as **open**; asking too much has
  no cost, asking too little costs data loss.
- Which marketplace supports ASC sorting. Trendyol and n11 support it, no
  parameter was seen on Hepsiburada. Where it is not supported, instead of rule
  2 the compensation is "pull the same window two rounds in a row, idempotency
  handles it". To be verified one by one for each marketplace.
