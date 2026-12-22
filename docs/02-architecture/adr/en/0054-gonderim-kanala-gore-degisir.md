# ADR-0054 — Every step of the dispatch differs by channel

- **Status:** Accepted
- **Date:** 2026-12-14
- **Decision maker:** Software developer
- **Decision type:** technical
- **Changed clause:** The two-state status model of
  [ADR-0053](0053-urun-gonderimi.md) §5 and the "a second dispatch does not
  open, it updates" rule of §7 fell. **ADR-0053's other decisions remain in
  force:** the dispatch not keeping the user waiting (§1), the unit of work
  being product × channel × target seller and the variants going together (§2),
  the queue being the outbox (§3), the payload being built by the channel
  adapter (§4), the tracking key being stored and the result asked separately
  (§6), missing data not starting a dispatch (§8).
  Also the **Trendyol and Pazarama rows in ADR-0053's context table are
  factually wrong**; the correct ones are below.
- **Related:** [ADR-0053](0053-urun-gonderimi.md), [ADR-0012](0012-gateway.md),
  [ADR-0014](0014-outbox.md), [ADR-0023](0023-senkronizasyon.md)

## Context

ADR-0053 described the product dispatch of four marketplaces with a single
pattern. Then the four marketplaces' official sources were scanned one by one
(14 December 2026) and the pattern was seen not to hold in three places.

**First, two factual corrections.**

ADR-0053's context table wrote the following:

| | Written in ADR-0053 | The correct one |
|---|---|---|
| Trendyol dispatch endpoint | `POST .../sellers/{id}/products` | `POST .../sellers/{sellerId}/v2/products` |
| Pazarama result endpoint | product detail query | `GET /product/getProductBatchResult` |

Trendyol's product-create endpoint without the v2 prefix **was deprecated on 15
October 2026**; when the ADR was written that address was already dead. On
Pazarama the `lake-projections` endpoint is not for adding a product but for
price/stock and opening/closing for sale.

## Decision

### 1 · The status is three layers, not two

ADR-0053 §5 defined two states: our dispatch state and the marketplace's listing
state. The research surfaced a third layer and showed all three to be
independent:

| Layer | Its question | Example |
|---|---|---|
| **The job's state** | Was the request processed? | Trendyol `COMPLETED`, n11 `PROCESSED` |
| **The item's result** | Was this barcode accepted? | Trendyol `items[].status`, n11 `skus.content[].status` |
| **The listing's state** | In what status is the product in the marketplace? | Trendyol `pendingApproval`, Hepsiburada `MISSING_INFO` |

The three are stored separately and none is derived from another.

Evidence: the n11 document explicitly writes the `PROCESSED` + all items `FAIL`
situation. On Hepsiburada the product can stay in "information missing" status
while `importStatus: SUCCESS`. On Trendyol `failedItemCount > 0` can occur while
`COMPLETED` is returned.

### 2 · There are two polling loops

ADR-0053 §6 foresaw a single result query. It is not enough.

| | Tracking-key loop | Reconciliation loop |
|---|---|---|
| Its question | Was the request processed? | In what status is the listing? |
| Its key | `batchRequestId` / `trackingId` / `taskId` | **Our code** (barcode, stock code) |
| Its lifetime | Hours — **4 hours** on Trendyol and Pazarama | Continuous |
| It ends | When the result is read or the window closes | Never |

Rationale: the key lifetime is short, the approval process is long, and **on all
four marketplaces the approval time is not written down**. The n11 document says
it directly: product approval is not learned from the task.

When the key window closes the job does not count as an error; it is handed off to
reconciliation.

### 3 · There is no single job called "update"

ADR-0053 §7 said "a second dispatch does not open, it updates". It is not
universal:

| | Content update |
|---|---|
| Trendyol | One service when unapproved, three separate services when approved. Barcode, model code, brand and category never change when approved |
| Hepsiburada | Two separate paths by status: `import` again, or partial update via `ticket-api` |
| n11 | Only in `Active`/`Suspended` status. Brand, color, size are **never** updated |
| Pazarama | **No content-update endpoint.** Title and image only from the seller panel |

The pipeline cannot say "update" to the adapter. What is asked is this: *while
this listing is in this status, can you update these fields?* The answer comes
from the channel and the status.

### 4 · The error text is stored raw, no code is looked for

None of the four gives an error **code**. Trendyol's `failureReasons` is a
codeless string array, n11 a free Turkish sentence, Pazarama's `errorReason` free
text, Hepsiburada text scattered across three separate fields.

The text is stored raw and shown raw on screen. More than one text can be
returned for the same item; all are stored, none is chosen.

### 5 · A field that cannot be verified is not bound to a type

The research left fields that cannot be verified on all four marketplaces: n11's
`rejectInfo` sub-schema, the field of Pazarama's rejection reason, Hepsiburada's
result query path, the contradiction between two official sources on Trendyol's
`attributes` naming.

These fields are stored as raw JSON, not bound to a type, and logged on the first
live dispatch. An unknown enum value is not an error; it falls to the safe side.

## Consequences

- The dispatch job record holds the three states in separate fields.
- Two background jobs are written: the key poller and reconciliation.
- The adapter interface asks not "update" but "can you update these fields in
  this status".
- Room is reserved in the record for the raw status, the raw error text and the
  unresolved JSON fields.
- The Trendyol adapter uses the v2 address and sends a `User-Agent` header.

## Why not the others

### Translating the statuses into a common dictionary

The four marketplaces' statuses could be gathered into a single set; the screen
would speak a single language.

Eliminated because the user sees the marketplace's own word in the marketplace
panel. If instead of "Awaiting Approval" we write a word we produced, he cannot
find its counterpart in the panel. Besides, the mapping breaks every time a
marketplace adds a status, and its breaking is not noticed.

### Polling the key indefinitely with a single loop

Less code. Eliminated because the key is invalid after four hours and approval
takes days; the loop would never see the product go on sale.

### Classifying and coding the error texts

Deriving a code from the text and acting accordingly was considered. Eliminated
because the texts are in the marketplace's hands and change without notice; the
mapping breaks silently and produces wrong behavior. Classification is done only
for the retry decision, at the coarsest level.
