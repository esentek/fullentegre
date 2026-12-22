# ADR-0053 — Product dispatch runs through a queue, the result is asked separately

- **Status:** Accepted
- **Date:** 2026-12-14
- **Decision maker:** Software developer
- **Decision type:** technical
- **Changed clause:** The two-layer status model of clause 5 and the "a second
  dispatch does not open, it updates" rule of clause 7 fell →
  [ADR-0054](0054-gonderim-kanala-gore-degisir.md). The status is three-layered;
  the update path differs by channel and status, and on Pazarama there is no
  content-update endpoint at all. **The other clauses of this ADR — 1, 2, 3, 4,
  6 and 8 — remain in force.**
  Also the **Trendyol and Pazarama rows in the context table are factually
  wrong** (the correct ones are in ADR-0054): Trendyol's product-create
  endpoint without the v2 prefix was shut down on 15 October 2026, and on
  Pazarama the result of adding a product is asked with `getProductBatchResult`.
- **Related:** [ADR-0014](0014-outbox.md), [ADR-0023](0023-senkronizasyon.md),
  [ADR-0012](0012-gateway.md), [ADR-0006](0006-port-yerlesimi.md),
  [ADR-0048](0048-katalog-firmanin-ilan-saticinin.md),
  [ADR-0049](0049-kalem-bagi-varyantta.md), [ADR-0050](0050-varyant-stogu-elle-girilir.md),
  [ADR-0051](0051-tekillik-kurallari.md)

## Context

The product form today produces and stores the data ready for dispatch: product
fields, variants, marketplace-specific barcode and seller code, category,
attribute values, target seller and transfer template. **There is no sending
code.** In the channel adapters only the field rules (crop, pad, uppercase) sit.

All four marketplaces' product-create endpoints also work **asynchronously**: the
product is not opened at the moment of the request, a tracking key is returned,
and the result will be asked separately.

| Marketplace | Product-create endpoint | Tracking key | Result endpoint |
|---|---|---|---|
| Trendyol | `POST /integration/product/sellers/{id}/products` | `batchRequestId` | `getBatchRequestResult` |
| Hepsiburada | `POST /product/api/products/import?version=1` (form-data) | `trackingId` | status query service |
| n11 | `POST /ms/product/tasks/product-create` | `ID` (taskId) | `task-details/page-query` |
| Pazarama | `POST /product/create` | request identifier | product detail query |

All three say the same thing: the request is accepted, the result becomes clear
minutes later and is read with a separate query.

## Decision

### 1 · The dispatch does not keep the user waiting

"Add to System and Marketplaces" does two things: it writes the record and opens
a **dispatch job** for each target. The screen returns immediately.

If it were sent synchronously the user would wait for four marketplaces'
responses and the form would lock when one of them slowed down. Besides, the
result is not clear in that response anyway.

### 2 · The unit of work: product × channel × target seller

One product can go to four channels, and in each channel to several sellers. Each
triple is a separate job: the credentials belong to the seller (ADR-0048), the
rate limit and circuit breaker belong to the channel (ADR-0012).

Within one job **all variants** of that product go together. The marketplaces
expect the variants in a single request, with a common model code (the table in
the context of ADR-0051); if they are sent separately the cards split.

### 3 · The queue is the outbox

The job row is written in the **same transaction** as the record (ADR-0014). If
the record is written and the job is not, the product never goes; if the job is
written and the record is not, a nonexistent product is sent. The two either both
happen or neither does.

The sender is a separate background job and reads from the outbox.

### 4 · The payload is built by the channel adapter

Each channel's JSON is built by its own adapter (ADR-0006). The field rules are
already there: barcode padding, uppercasing the seller code, title cropping,
cropping the model code.

The application layer knows no marketplace's field name; it gives the adapter the
product, the variants and the resolved values, and in return receives the body.

### 5 · Two states are kept separate: dispatch and listing

The dispatch job carries these states (the values are the literal
`DispatchStatus` constants in the code, so they stay in Turkish):

```
bekliyor -> gonderildi -> sonuclandi
                       -> reddedildi (with reason)
     \-> gonderilemedi (network/credential error, retried)
```

The listing's own state is separate (opened, awaiting approval, passive) and is
read from the marketplace. The two are not mixed: the dispatch can succeed and
the listing be rejected.

### 6 · The tracking key is stored, the result is asked separately

The key in the dispatch response is written to the job. A second background job
asks for the key and writes the result into the publication per variant: if
opened, the identifier in the marketplace; if rejected, **the marketplace's own
error text**.

The error text is stored as is and shown on screen that way. If it were replaced
with our own sentence the user would look at the marketplace panel and not find
the same thing.

### 7 · A second dispatch does not open, it updates

A second dispatch for the same triple does not reopen the product; it updates it
(`updateProducts` / `product-update`). Which one is called is decided by the
marketplace identifier in the publication record: if present, update; if not,
open.

If open were always called the marketplace would reject with "this barcode
already exists"; if update were always called a new product would never be
opened.

### 8 · Missing data does not start a dispatch

For a target whose required field is missing, no job is opened at all; the gap is
told to the user at the moment of save. Going to the marketplace and being
rejected is a response that comes minutes later; saying it in the form is
immediate.

## Consequences

- `catalog.product_dispatches` table: product, channel, target seller, status,
  tracking key, attempt count, last error, timestamps.
- The marketplace identifier and last error fields are added to the
  `channel_publications` row.
- Two capabilities are added to each channel adapter: build and send the body,
  ask for the result.
- Two background jobs: the sender and the result asker.
- The dispatch status appears on the product form; a rejected target's reason is
  written on its row.

## Why not the others

### Sending synchronously inside the save

The least code. Eliminated because the user waits for four marketplaces'
responses, the form locks when one slows down, and the result is not clear in
that response anyway. Moreover on a network error — is the record to be rolled
back, or does the product stay saved but not sent — both are bad.

### Sending each variant with a separate request

It would be simpler for a single-variant product. Eliminated because the
marketplaces expect the variants with a common model code, in a single request;
when sent separately the cards split and the user sees three separate listings in
the marketplace panel.

### Saying "sent" without waiting for the result

The job could be sent and forgotten. Eliminated because the marketplace's
rejection comes minutes later and the user would assume his product is on sale and
wait. The reason for the rejection is as valuable as the dispatch itself.

### A direct queue library instead of the outbox

A separate queue service could be set up. Eliminated because the single-binary
decision stands and writing the record and the job in the same transaction is
only possible in the same database (ADR-0014).
