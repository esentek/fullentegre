# ADR-0020 — Product and listing history

- **Status:** Accepted
- **Date:** 2026-11-29
- **Decision owner:** Software developer
- **Changed clause:** Table and type names →
  [ADR-0041](0041-katalog-kalem-modeli.md). Instead of `catalog.product_history`,
  `catalog.item_history`; instead of `Product`, `Item`. The body below keeps the
  old names; it is not corrected. **This ADR's decision — history is domain data,
  not an audit trail; it is split into two separate tables; two price fields are
  kept; deviation is detected and reverting to the old value is possible —
  remains in force.**
- **Related:** [ADR-0010](0010-domain-olayi.md), [ADR-0016](0016-veritabani.md), [ADR-0023](0023-senkronizasyon.md), [ADR-0041](0041-katalog-kalem-modeli.md)

## Context

There are two needs, and both rest on the same data.

**First need:** when the user clicks on a product they want to see its history —
when the price changed, who changed the title, whether the marketplace approved
the update request. This information exists in the marketplace panels; it needs
to exist in the application too.

**Second need:** during campaign periods the seller changes the price directly
from the marketplace panel. The price in the application no longer reflects
reality. The seller wants to see this and, if necessary, revert to the old
price.

The second need derives from the first: to be able to revert to the old price,
the old price must have been stored.

Two things must not be confused. The progress state of a bulk job (percentage,
total / done / succeeded / failed) is not history, it is a snapshot report.
History is a durable, queryable record.

## Decision

**This is not an audit trail, it is domain data.** The user sees it; it is not
kept for an administrator's audit. Therefore the owner of the data lives in the
module's own schema ([ADR-0016](0016-veritabani.md)) and the aggregate writes
it.

It is split into two tables, because they are two separate things:

```
catalog.product_history    title, description, barcode, image
                           the product's own information, independent of the marketplace

listing.listing_history    price, stock, on sale / delisted
                           per seller × marketplace × product
                           the same product's Trendyol price and n11 price are separate rows
```

Row contents:

| Field | Content |
|---|---|
| `zaman` | the moment the change happened |
| `kim` | user name; for records coming from the marketplace, the marketplace name |
| `islem` | a value from a fixed list |
| `eski` | previous value |
| `yeni` | next value |

The `islem` field is a **code constant**, not free text:

```
price_changed · title_changed · description_changed · stock_changed
update_requested · marketplace_approved · marketplace_rejected
changed_on_marketplace
```

The rationale for banning free text: if the same action is written in one place
as `fiyat_degisti` and in another as `price_update`, the history becomes
unsearchable. This is the shared warning of the sources measured on the Go side.

The record is written **in the same transaction as the change**. There is no
half-written history.

### Two prices on a listing

To make deviation visible, a single price field is not enough:

```
target_price      what we want — entered from the panel
observed_price    what currently shows on the marketplace
observed_at       when this information was read
```

If a single field is kept, either what was wanted or the reality is lost.

Deviation detection is done in the product sync
([ADR-0023](0023-senkronizasyon.md)):

```
1  read price and stock from the marketplace  ->  write to observed_price
2  observed_price != target_price  AND  do we have no pending submission?
   -> we did not do it, it was changed from the panel
   -> a "changed_on_marketplace" row in listing.listing_history
   -> the listing is marked DEVIATED, a warning in the panel
```

The condition in the second step matters: when we send a price, the marketplace
does not apply it immediately. During that interval `observed_price !=
target_price` holds but this is not a deviation. The submission is marked
"pending" and the deviation check does not look at pending listings.

### Revert

History is not just a list, it is a source for reverting:

```
10 March 09:00   Ahmet      price_changed           100.00 -> 120.00
14 March 11:00   Trendyol   changed_on_marketplace  120.00 ->  95.00  [DEVIATION]

the user says "revert to the old price"
   -> the previous target_price is read from history (120.00)
   -> it is sent to the marketplace again
```

## Why not the others

### A generic middleware in the `api/` layer

This was the first proposed solution, then withdrawn. It catches every write
request (`POST`, `PUT`, `DELETE`) in one place and cannot be forgotten. But what
it records is "what was requested" (`{"fiyat": 120}`), whereas what is wanted is
"old 100 → new 120". Reverting needs the old value and the middleware does not
know it.

A second problem: it helps deviation detection not at all. A change made on the
marketplace does not reach the application as an HTTP request.

### Deriving from domain events

A single writer subscribed to the events ([ADR-0013](0013-event-bus.md)). It
produces a meaningful record and, because the writer is in one place, is hard to
forget.

The reason for rejecting it: domain events do not carry the user identity
([ADR-0010](0010-domain-olayi.md)) and should not — who did it does not concern
the event. Adding the user to the event injects a presentation concern into the
domain. The aggregate already knows the old and new values; writing the history
row directly is less roundabout.

### An administrator audit trail (who, when, which IP)

A separate `denetim` schema, a writer subscribed to all events. It was part of
the decision for a while, then put out of scope: the application will be sold,
and the person who uses the history is the seller who uses the application. There
is no administrator role auditing.

The user name is still recorded, but it is not secret — it appears in the
history list.

### A shadow table with a database trigger

An `AFTER UPDATE` trigger copying the old row to a history table. Impossible to
forget. The cost: business logic slides into the database, the user identity
does not reach the trigger, and every column change produces a history row — no
meaningful action name.

### Event sourcing

The rationale is in [ADR-0007](0007-zengin-domain.md).

## Consequences

**Upside**

- When the user clicks on a product they see a single timeline: what they did
  and the marketplace's responses flow in the same list.
- Deviation is visible; the seller notices a change made from the panel.
- Reverting to the old price is possible, because the old value is stored.

**Cost**

- Writing history adds a responsibility to the aggregate methods; it can be
  forgotten and there is no mechanism enforcing it.
- The two tables are in two separate modules; to show a product's full history
  the interface has to read from two sources and merge them.
- The distinction between `target_price` and `observed_price` requires every
  piece of code that reads a price to decide which it wants.
- The history tables grow; for a seller who changes prices often they swell
  quickly.

**Left to the code**

- After how long the "pending submission" state times out. If the marketplace
  never applies it, the listing must not stay "pending" forever.
