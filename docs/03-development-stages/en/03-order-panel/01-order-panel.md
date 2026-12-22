# Order panel

- **Date:** 2026-12-03
- **Screen:** Order panel
- **OpenSpec change:** `06-siparis-paneli`

This file describes the **whole** order panel: what is on the screen, which
marketplace status falls to which status of ours, which action is reported to the
marketplace, which endpoint is called when.

What is not in this file:

- Cancellation, return, and changing the carrier →
  [02-shipping-change-and-cancellation-return.md](02-shipping-change-and-cancellation-return.md)
- Printing the shipping label, splitting a package → not done yet

---

## 1 · What was requested

A panel that collects the seller's orders coming from the marketplaces onto a
single screen.

The basic rule: the seller must be able to use **both the marketplace's own
panel and ours** fully, and the two must not lock each other out. For this reason
the order has a separate local status with us; the marketplace's status is not
overwritten, it is **mapped**.

The row unit is not the order but the **package**. If an order has two packages,
when one is handed to the carrier the other is not affected.

---

## 2 · Screen layout

![Order panel screenshot](ekran-yerlesimi.png)

The screen consists of six regions:

| Region | Where |
|---|---|
| Marketplace column | Left, full height |
| Seller tabs | Top, with a waiting counter in the right corner |
| Local status tabs | Beneath the sellers |
| Bulk action strip | Above the list |
| Package list | Center |
| Page strip | Bottom |

**Seller tabs.** If a business partner was added to the system **with a
marketplace connection** — or a marketplace connection was later added to that
business partner — it appears here as a tab. A business partner with no
connection is not in the list. The firm's own record is always in the first
position.

**Marketplace column.** The marketplaces for which the selected seller has a
connection set up. The number beside it is the count of packages **waiting to be
shipped**: New + Ready to Ship. It is **independent** of the status tab — it
answers the question "how much work do I have left on this marketplace", not "how
many rows are in this tab". Switching to the Delivered tab does not change these
numbers.

**Status tabs.** Six local statuses. The counters are computed ignoring the
status filter; while you are on the New tab, the count of In Transit is also
shown.

**Top-right counter.** The count of packages waiting to be shipped across all
sellers. It is independent of the seller and marketplace selection.

**Bulk action strip.** The actions to be applied to the selected rows. The menu
content changes according to the current tab: on the New tab "Bulk Prepare
Package", on the Ready to Ship tab "Bulk Unpack Package". The number beside it is
the total matching the filter, and the "Live" indicator to the right says that
the list refreshes itself.

**Package list.** The row unit is the **package**. In the marketplace-status
column there are two labels: on top the marketplace's name, below it the Turkish
equivalent of the **raw status** on that marketplace. The server decides which
action appears on the button in the Actions column; there is no condition
mentioning a marketplace name on the desktop.

**Pagination.** Pagination is done on the database side (`limit`/`offset`). 20 /
50 / 100 per page; default 50, server ceiling 200. The total count comes from a
separate query — the number of returned rows does not tell you how many pages
there are. When the tab, seller, marketplace, or filter changes, it returns to
the first page and the selection is cleared. A bulk action is applied only to the
rows **on that page**.

---

## 3 · FullEntegre order panel statuses

The order statuses in each marketplace's own order panel are different. Instead
of applying each marketplace's order-panel statuses to our system, a **common
local status set** was created that covers them all — that is, one that
corresponds to each and every one of the statuses in the order panels of all
marketplaces. These are:

| Status | What it means | How it is entered |
|---|---|---|
| **New** | There is an order on the marketplace, not yet prepared with us | Pull cycle |
| **Ready to Ship** | We moved a package in New status to Ready to Ship | **Only the user, by hand** |
| **In Transit** | The carrier scanned the package | Pull cycle |
| **Delivered** | Reached the customer | Pull cycle |
| Cancelled | — | Pull cycle (out of scope) |
| Returned | — | Pull cycle (out of scope) |

Ready to Ship has a nuance; it is explained in section 5.

**Transition rules.** A package in transit does not go back to preparation. A
delivered package is not prepared again. Cancellation and return are final
states.

---

## 4 · Marketplace statuses — panel and API equivalents

Each marketplace's statuses are different both in its front panel and in its back
API. The tables below hold that mapping.

**Our New status covers two of the marketplace's buckets at once:**

| Marketplace | "new" bucket | "ready to ship" bucket |
|---|---|---|
| Trendyol | New | Processing |
| Hepsiburada | To Be Packaged | Ready to Ship |
| N11 | New | Approved |
| Pazarama | Your Order Was Received | Your Order Is Being Prepared |

This rule comes from the very first rule: **the seller must be able to use both
our system and the marketplace's own panel fully.** If the seller prepares the
order from the marketplace panel, our panel must not break, and vice versa.

Some integrators instead say *"do not change the status from the marketplace,
use only our panel."* We do not do that.

### 4.1 Trendyol

| In the seller panel | API status | With us |
|---|---|---|
| New | `Created` | **New** |
| Processing | `Picking` | **New** |
| Invoiced | `Invoiced` | **New** |
| In Transit | `Shipped` | **In Transit** |
| At Collection Point | `AtCollectionPoint` | **In Transit** |
| Undelivered | `UnDelivered` | **In Transit** |
| Delivered | `Delivered` | Delivered |
| Cancelled | `Cancelled`, `UnSupplied` | Cancelled |
| Returned | `Returned` | Returned |
| (split-off old package) | `UnPacked` | Cancelled |
| Awaiting payment | `Awaiting`, `Verified` | **NOT FETCHED** |

Three notes:

- **`Invoiced` is New with us** and that is correct. Trendyol's documentation:
  *"The moment you feed the Invoiced status, the phrase 'The order has been taken
  into processing' will appear in the Trendyol panel."* That is, issuing the
  invoice is not handing it to the carrier but an intermediate step of
  preparation — the package is still on the shelf. It is in the same bucket as
  `Picking`.

  It must not be confused with `Awaiting`: there **payment has not been
  approved**, the order is not yet real. In `Invoiced` the order is real, payment
  has been received, only the invoice has also been issued.
- `UnDelivered` **is not a return.** Documentation: *"Returned — the information
  that an order which did not reach the customer has come back to the
  supplier."* That is, an undeliverable package is still in the carrier network;
  the return completes only when it reaches the seller.
- `Awaiting` / `Verified` **is not fetched at all.** Documentation: *"orders
  awaiting payment approval. For orders in this status you must not take any
  action until they move to the 'Created' status."* At this stage the package
  number, cargo code, and carrier name also do not arrive.

### 4.2 Hepsiburada

| In the seller panel | API status / endpoint | With us |
|---|---|---|
| To Be Packaged | `Open` | **New** |
| Ready to Ship | `Packaged`, `ReadyToShip` | **New** |
| Package Unpacked | `Unpacked` | **New** |
| In Transit | `/packages/.../shipped` endpoint | **In Transit** |
| Delivered | `/packages/.../delivered` endpoint | Delivered |
| Undelivered | `/packages/.../undelivered` endpoint | Returned |
| Cancelled | `CancelledByCustomer/Merchant/Sap` | Cancelled |

#### What "the status is not in the body but at the endpoint" means

On the other marketplaces, when you pull a package, a field like
`status: "Shipped"` comes in its body — the **package itself** tells you the
package's status.

With Hepsiburada it is not so. To learn which packages are in transit, you go to
a separate address:

```
/packages/merchantid/{m}            → packages ready to ship
/packages/merchantid/{m}/shipped    → the ones in transit
/packages/merchantid/{m}/delivered  → the delivered ones
```

The returned record has no status field. The "this package is in transit"
information is held not inside the record but in **which address it came from**.
Every package coming from the `/shipped` address is in transit.

The practical consequence: we have to make four separate calls. If one is
skipped, the packages in that bucket **do not appear at all** in the panel. And
that is exactly what happened — because three closed endpoints were not called,
the In Transit tab was empty for all sellers.

#### The shipping and delivery endpoints do not give the whole package

The record returned from those three endpoints carries the following:

```
PackageNumber · OrderNumber · Barcode · DeliveredDate
```

**There is no product line, no customer name, and no address.** That is, the
endpoint says "this package was delivered", not "this package consists of these
products".

For this reason those packages are first born **without lines** with us: they
appear in the panel with a package number and a cargo code, the product column
stays empty. The product information is additionally pulled from the detail
endpoint by order number and completed. Making up a line would have meant a wrong
product and a wrong amount in the panel.

#### Why `Unpacked` is a "live" package

With Hepsiburada, when you unpack a package (Unpack), the package disappears but
**the order keeps standing**: the lines inside it fall back into the "Orders With
Completed Payment" list and wait to be packaged again.

That is, `Unpacked` = "this order is still waiting for its work". With us it falls
to **New** status.

On Trendyol and N11 the same word means **the exact opposite**: there `UnPacked`
is the leftover empty shell of a split package. New packages have been born in
its place, that shell is dead. With us it falls to **Cancelled**.

The same word, two opposite meanings. The mapping therefore cannot be kept in a
common table; it lives in each marketplace's own code.

### 4.3 N11

| In the seller panel | API status | With us |
|---|---|---|
| New | `New` (SOAP), `Created` (REST) | **New** |
| New, past deadline | `LATE_SHIPMENT` | **New** |
| Approved | `Approved`, `Picking`, `Accepted` | **New** |
| Shipped | `Shipped` | **In Transit** |
| At Collection Point | `Shipped` + `deliveryAddressType` | **In Transit** |
| Delivered | `Delivered`, `Completed` | Delivered |
| Cancelled | `Cancelled`, `Rejected`, `UnSupplied` | Cancelled |
| Returned | `Claimed`, `Returned` | Returned |
| (split-off old shell) | `Unpacked` | Cancelled |

#### N11 works with two separate services

A single endpoint is not enough, both are needed at once:

| Service | What it gives |
|---|---|
| SOAP `DetailedOrderList` | The order's detail: customer, lines, amounts |
| REST package list | The package number and cargo tracking info |

If the same order exists in both, the SOAP row is kept; REST only completes the
package number and cargo code.

#### Only one status can be queried per cycle

When N11's SOAP endpoint is called repeatedly it gives the error *"detailedOrders
can be updated at certain intervals"* and rejects **the entire cycle**.
Furthermore, only one status can be queried in a single call.

For this reason the statuses are visited **in sequence**: one per cycle, with a
cursor remembering the next one. About 20 seconds must pass between two calls.

The list is ordered so that open statuses come first — so that the most-watched
ones in the panel are queried earliest:

```
New → LATE_SHIPMENT → Approved → Shipped → Delivered → Completed → Rejected → Claimed
```

`LATE_SHIPMENT` cannot be skipped: a **new** order past its deadline falls to this
status and no longer comes from the `New` query. As long as it was not in the
list, those orders did not appear in the panel at all — and they were the most
urgent ones.

#### A collection point is not a separate status on N11

The package status is still `Shipped`. What distinguishes it is the
`deliveryAddressType` field being `KTN`, `EASYPOINT`, or `PUP`. When it is of
that type and `Shipped`, the N11 panel says "At Collection Point"; with us it is
**In Transit** — the package is really on the way.

### 4.4 Pazarama

| In the seller panel | Code | With us |
|---|---|---|
| Your Order Was Received | `3` | **New** |
| Your Order Is Being Prepared | `12` | **New** |
| Your Order Is At the Store | `16` | **New** |
| Cancellation Process Started | `18` | **New** |
| Handed to Carrier | `5` | **In Transit** |
| At Collection Point | `19` | **In Transit** |
| Delivered | `11` | Delivered |
| Return Rejected | `9` | Delivered |
| Cancelled, Could Not Be Supplied, Undelivered | `6`, `13`, `14` | Cancelled |
| Return process / approved / completed | `7`, `8`, `10` | Returned |

#### On Pazarama the statuses are numbers

While the other marketplaces send names like `Shipped`, `Delivered`, Pazarama
sends a number: `3`, `5`, `11`. We hold the Turkish equivalent shown in the
panel.

#### `12` is both preparation and gate

On Pazarama preparation is not just a status change — **the cargo card can be
opened only after the order has been moved to `12`.** For this reason "Prepare
Package" must be reported to the marketplace.

There is no turning back: you cannot go from `12` to `3`, i.e. the package cannot
be unpacked. The button is simply not drawn.

What is more, preparation is not innocent. For an order moved to `12` but not
handed to the carrier, Pazarama starts an **automatic return process** and the
seller score drops. The confirmation box tells the user this.

#### `14` (Undelivered) is a FINAL state here

Its documentation says: for digital-delivery products the order, after `12`, is
moved directly to `11` (Delivered) or `14` (Undelivered), **skipping the shipping
steps**.

That is, `14` is where the flow ends. The **same word, opposite meaning** as
Trendyol's `UnDelivered`: there the package is still coming back through the
carrier network, here the process is closed.

---

## 5 · Panel Info Table — the behavioral differences of the marketplaces

This table lives in the code as `application.Capabilities` and drives **two
things at once**: which button will appear, and whether the local status depends
on the marketplace. Under no condition does a marketplace name appear on the
desktop.

| | Trendyol | Hepsiburada | N11 | Pazarama |
|---|---|---|---|---|
| **Is Prepare Package reported to the marketplace** | No | **Yes** | **Yes** | **Yes** |
| Its equivalent in the notification | — | `Packaged` | `Approved` | `12` |
| **Is there an Unpack Package** | **Yes** | **Yes** | No | No |
| Is unpacking reported | No | **Yes** | — | — |
| Does the cargo code go away on unpack | No | **Yes** | — | — |
| Does the cargo code arrive in "new" | **Yes** | No | **Yes** | **Yes** |
| Backward query limit | 180 days | 180 days | **14 days** | 180 days |
| Longest range in a single request | 14 days | unlimited* | 14 days | 1 month |

\* The Hepsiburada package endpoints are traversed from start to end with
`limit`+`offset`; the date limit does not come from the request itself.

**What this means in practice:**

- **Trendyol** — the cargo code arrives the moment the order drops. "Prepare
  Package" is entirely **our own record**; no request is sent to Trendyol.
  "Unpack Package" is likewise. Both must be instant and error-free.
- **Hepsiburada** — the cargo code does not arrive. "Prepare Package" goes to the
  marketplace **of necessity**; the package is created there and we get its code
  only then. "Unpack Package" also goes and **invalidates the cargo code** — the
  user is warned in the confirmation box.
- **N11** — even if the cargo code arrives, the order must be moved to "Approved"
  in the panel, so preparation is reported. A prepared package **cannot be
  unpacked**; the button is simply not drawn.
- **Pazarama** — preparation moves the order to `12`, and the cargo card can be
  opened only after that. There is no return from `12` to `3`, no unpacking. Also,
  for an order prepared but not handed to the carrier, Pazarama starts an
  **automatic return** and the seller score drops; the confirmation box says this.

### The unbreakable rule

> A marketplace's **ready-to-ship** order may stand as **New** with us.
> A marketplace's **to-be-packaged** order **cannot be found** as **Ready to
> Ship** with us.

The second direction is impossible because if the preparation notification fails,
the local status does not change at all — the user is not lied to. If the
notification succeeds, the marketplace's status is written without waiting for the
next cycle; otherwise an impossible pair would remain in the panel, like "ready
to ship with us, to be packaged on the marketplace".

If the marketplace has already prepared it, the request is **not sent** and the
confirmation box **does not appear**: there is nothing to change there. The server
makes the decision (`prepare_notifies`), the desktop looks at it; if the two
diverged, the user would have taken an action other than the one they confirmed.

---

## 6 · Pull cycle

There are two timer jobs, both calling the same handler; the only difference is
in the window.

| Job | Interval | Its window |
|---|---|---|
| Open order cycle | **10 s** | From the cursor; descends to our oldest open order |
| Closed order cycle | **60 s** | The same, but **sends no request** if we have no open order |

**The window is the earliest of three anchors:**

```
  cursor         ->  "I had come up to here last"
  oldest open    ->  "I still do not know the fate of this order"
  first connect  ->  if neither exists, the past the marketplace permits
```

The cursor alone is not relied on: the cursor may have come up to last evening,
but if we have a three-week-old open order, the cycle is not counted as complete
until its fate is asked. The window start is pulled back 5 minutes — the moment we
write the cursor and the moment the marketplace put the order in the list are not
the same.

**A long window is split into slices** (Hepsiburada 24 hours, Trendyol 14 days,
Pazarama 1 month) and the **cursor advances only to the end of the completed
slice**. If an error occurs in the third slice, the cursor stays at the end of the
second, the orders of the first two have been written, and the next cycle
continues from the third.

### Which endpoint is called

| Marketplace | Endpoint | Note |
|---|---|---|
| Trendyol | `GET /integration/order/sellers/{id}/orders/stream` | Cursor-based, **no status filter** |
| Hepsiburada | `/orders/merchantid/{m}` | Unpackaged lines, `limit` at most 50 |
| | `/packages/merchantid/{m}` | Ready-to-ship packages, `limit` at most 10 |
| | `.../shipped`, `.../delivered`, `.../undelivered` | Closed statuses |
| | `/orders/merchantid/{m}/ordernumber/{no}` | The product and date of line-less packages |
| N11 | SOAP `DetailedOrderList` | One status per cycle |
| | REST package list | The package number and cargo tracking |
| Pazarama | `POST /order/getOrdersForApi` | Page loop, `pageSize` 200 |

**On Trendyol there is no status filter.** As long as a filter is kept, forgetting
to write one status means silent data loss — live, `Cancelled`, `Returned`, and
`UnDelivered` were not in the list. A single call without a status covers every
status.

---

## 7 · When the server has been down

When the computer has been off for a week and is turned on, the status on the
marketplaces should also be visible with us.

The mechanism: the window is derived from the cursor **and** from our oldest open
order. A server down for two weeks has a cursor two weeks old; the window opens
that much, the adapter splits it into slices and closes it by spreading it across
cycles. Because it is tied not to the calendar but to **our own record**, no gap
is skipped.

**The intermediate steps that happened while it was down are not seen.** If an
order dropped and was handed to the carrier while it was down, at startup it
appears directly as **In Transit**; no record is created as if it had passed
through the New and Ready to Ship stages. This is not a loss but
**unobserved past** — the marketplace does not give those intermediate steps
retroactively.

The packages coming from Hepsiburada's shipping and delivery endpoints that we
never saw are born **without lines**; they appear in the panel with a package
number and a cargo code, and the product information is completed from the detail
endpoint at 10 orders per cycle. A completed one is not queried again, the work
finishes on its own.

---

## 8 · Which actions exist

| Action | Where it appears | What it does |
|---|---|---|
| **Prepare Package** | Only on a package in New status | Makes the local status Ready to Ship; reports if the marketplace requires it |
| **Unpack Package** | Only in Ready to Ship, on a supporting marketplace | Moves the local status back to New |
| **Bulk Prepare / Unpack Package** | Bulk Actions menu | Applies to the selected rows in sequence; if one blows up the others continue |
| **Order Details** | On every row | Opens the full record of the package |
| **Panel Info Table** | Top bar | Shows the table in section 5 |
| **Change Carrier** | In New and Ready to Ship, on a supporting marketplace | Changes the carrier on the marketplace → [02](02-shipping-change-and-cancellation-return.md) |
| **Bulk Change Carrier** | Bulk Actions menu | Offers a separate carrier choice for each marketplace → [02](02-shipping-change-and-cancellation-return.md) |
| Shipping label, splitting a package | — | **Not yet** |

A status-changing action is never offered on a marketplace that has **no
declaration** for it.

---

## 9 · Context and code

| | |
|---|---|
| Context | `Order Management` · `Sales Platform Accounts` · `Business Partners` |
| Aggregate | `Order`, `Package`, `OrderLine` |
| Value object | `LocalStatus`, `MarketplaceView`, `FulfillmentModel`, `SyncWindow` |
| Schema and tables | `orders.orders`, `orders.packages`, `orders.order_lines`, `orders.sync_cursors` |
| Mechanism | timer · cursor · circuit breaker · rate limit · migration |

---

## 10 · Applied decisions

- [ADR-0005](../../../02-architecture/adr/en/0005-katmanlar.md) layers
- [ADR-0006](../../../02-architecture/adr/en/0006-port-yerlesimi.md) port placement
- [ADR-0019](../../../02-architecture/adr/en/0019-idempotency.md) reprocessing is harmless
- [ADR-0023](../../../02-architecture/adr/en/0023-senkronizasyon.md) synchronization
- [ADR-0036](../../../02-architecture/adr/en/0036-guvenlik-tabani.md) record ownership
- [ADR-0037](../../../02-architecture/adr/en/0037-kod-ve-belge-dili.md) code and document language
- [ADR-0040](../../../02-architecture/adr/en/0040-use-case-yerlesimi.md) use case placement
