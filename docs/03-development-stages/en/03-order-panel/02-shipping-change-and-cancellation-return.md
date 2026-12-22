# Carrier change, cancellation, and return

- **Date:** 2026-12-03
- **Screen:** Order panel
- **OpenSpec change:** `07-iptal-iade-ve-kargo`

[01-order-panel.md](01-order-panel.md) describes the panel and left cancellation,
return, and carrier change out of scope. This file describes those three.

Still out of scope: printing the shipping label, splitting a package.

---

## 1 · What was requested

There were two separate gaps.

**First: cancellation and return did not appear in the panel.** The Cancelled and
Returned tabs in the panel were nearly empty. The cause was twofold:

- Trendyol's return claim was never pulled. When a customer started a return, the
  order stayed in the Delivered tab with us.
- Hepsiburada's closed packages never appeared, and Hepsiburada's cancellation
  endpoint **does not exist**. A cancelled package becomes apparent only by
  disappearing from the lists.

The operational cost of this: the user thinks an order that has entered the
return process is delivered, or tries to prepare a cancelled order.

**Second: the carrier could not be changed.** When the seller broke off its
agreement with a carrier, or the carrier did not serve that region, the package's
carrier had to be changed one by one from the marketplace panel.

The requested rule: *there will be no package that is in delivered status and at
the same time appears in return status.* A package stands in a single tab.

---

## 2 · The local status rule

Two of the panel's six local statuses are the subject of this work:

| Local status | Panel tab | Is it a final state |
|---|---|---|
| `cancelled` | Cancelled | yes |
| `returned` | Returned | yes |

Both are **final states.** Once a package falls to cancelled or returned, it does
not come back. The rationale: in the database `local_status` is a **single**
column and the `ck_packages_local_status` check locks it to one of six values.
The list query works with `WHERE p.local_status = $N`. That is, a row appearing in
two tabs at once is not something the schema allows — the requested rule is
embedded not in the code but in the **schema**.

Live verification: there are 631 packages, the sum of the tab counters is 631, and
the count of distinct package IDs is 631.

---

## 3 · A return claim is a separate signal

There is a design decision here that needs to be understood.

A return **is not the package's status.** On Trendyol, while a package keeps
standing in `Delivered` status, the customer can open a return claim. The endpoint
that queries the package status is not aware of the return claim at all; the claim
lives at a separate endpoint (`/claims`).

For this reason a separate interface was defined on the port side:

```
application.ClaimFetcher
    FetchClaims(ctx, sellerID, creds, SyncWindow) -> []PackageStatusReport
```

**An optional interface** — that is, not every adapter must implement it. Which
marketplace pulls the return claim is written in the table inside `module.go`, not
with type checks scattered through the code:

```go
claimFetchers := map[domain.Marketplace]application.ClaimFetcher{
    domain.Trendyol: ty,
}
```

The table is a single row today. On N11, Pazarama, and Hepsiburada the return
information comes from the package's own status, and no separate endpoint is
needed.

### The return claim has its own window

The pull cycle normally looks "from the oldest open order to today". For a return
claim this is not enough: **a return claim is independent of an open order.** Even
if the seller has not a single open order, a return claim can be opened on an
order delivered three weeks ago.

On first setup, if there was no open order, the return window never opened and the
claim did not appear. This was fixed: the return claim has **its own cursor**.

| | Value |
|---|---|
| Cursor name | `claims` |
| First window (if the cursor was never written) | 30 days |
| Overlap margin | 5 minutes |
| Cycle frequency | 60 seconds (the closed order cycle, ADR-0023) |

The overlap margin serves this purpose: the window start is pulled back 5 minutes
every cycle, so that a record standing exactly on the boundary does not fall
between two cycles and get lost. Processing the same record twice is harmless
([ADR-0019](../../../02-architecture/adr/en/0019-idempotency.md)).

### Which return status is Returned with us

All of Trendyol's claim statuses fall to Returned with us:

```
Created, WaitingInAction, Accepted, Rejected,
WaitingFraudCheck, Unresolved, InAnalysis   ->  Returned
```

Two decisions need explaining:

- **`Created` is also Returned.** The moment the customer presses the return
  button this status is born, and the order is no longer in the seller's hands. If
  one waits, an order standing in the Delivered tab in the panel is actually in the
  return process; the user works with wrong information.
- **`Rejected` also stays Returned, it does not go back to delivered.** A rejected
  claim on Trendyol is open to objection, and the package has most of the time
  already reached the seller. Besides, in the local status rule return is a final
  state.

Above the return row in the panel the **response deadline** is also shown (the
`claim_deadline` column): the last moment by which the claim must be answered.

---

## 4 · `UnDelivered` means something different on two marketplaces

This is the most insidious trap found in this work and needs to be noted.

| Marketplace | What `UnDelivered` means | Our status |
|---|---|---|
| Trendyol | The delivery **attempt** failed; the package is still in the carrier network. The return completes only with `Returned` | **In Transit** |
| Hepsiburada | `/undelivered` is a **closed** endpoint; the documentation counts it in the same group as `/shipped` and `/delivered`. The package did not reach the customer, it is coming back to the seller | **Returned** |

The Trendyol side was initially mapped wrong: `UnDelivered` was being dropped to
Returned. The result was this — a package shown as In Transit in the Trendyol
panel was lost under Returned with us, and the numbers did not match (12 with us,
13 on Trendyol). After the fix, 13 = 13.

Trendyol's documentation separates the two clearly:

```
UnDelivered   "the information returned when the order cannot be delivered to the customer"
Returned      "...the information that it has RETURNED to the supplier. After this
               status no status change can be made"
```

Making the two mappings resemble each other in the name of "consistency" breaks
one of them. For this reason the decision belongs to the adapter and the rationale
is written as a comment in both files.

---

## 5 · Hepsiburada's cancellation gap and detecting a lost package

On Hepsiburada there is **no `/packages/.../cancelled` endpoint**; if it is
called, it returns 404. Cancellation information comes only from the `/orders`
list, as `CancelledByCustomer`, `CancelledByMerchant`, `CancelledBySap`. But when
a packaged order is cancelled it does not appear in that list either — it
**disappears silently**.

The solution: counting the package's disappearance from the lists as a signal.

```
  cycle 1       package in the list    ->  missing_since = NULL
  cycle 2       package GONE           ->  missing_since = now   (KayipAdayi)
  cycle 3..N    package GONE, 3 min    ->  local_status = cancelled (KayipKesin)
  any           package came back      ->  missing_since = NULL
```

The wait period is `domain.KayipBeklemeSuresi = 3 minutes`. Why it is not
cancelled immediately: marketplaces can temporarily drop a package from all lists
at once. If no period is granted, a real order is cancelled by mistake — this is a
worse error than a lost order, because the user cannot find the package they
prepared in the panel.

### Three safeguards

Because this mechanism is dangerous, it is surrounded by three safeguards:

1. **The wait period** — no package is closed before the 3 minutes are up.
2. **Only open packages are candidates** — `LocalStatus.KayipSayilabilir()` is
   true only in open statuses. It is normal for a closed package not to appear in
   the list.
3. **The `FullOpenListing` capability declaration** — detection runs only on a
   marketplace that returns **all** of the open packages.

The third one prevented a wrong cancellation live. The detection rests on this
assumption: "if it is not in the list, it is not on the marketplace either." This
assumption is true only when the pull cycle traverses all open packages.
Trendyol's pull is **date-windowed** — a package that does not fall into the
window stands on the marketplace even though it is not in the list. When detection
was enabled, a Trendyol package the user had prepared by hand became a cancellation
candidate. A flag was added:

| Marketplace | `FullOpenListing` |
|---|---|
| Hepsiburada | **true** |
| Trendyol | false |
| N11 | false |
| Pazarama | false |

The decision is made by the domain (`domain.KayipAsamasi`), and it takes the time
from outside; this way the domain does not read the clock and the decision stays
testable.

---

## 6 · Carrier change

### On which marketplace it exists

```go
carrierChangers := map[domain.Marketplace]application.CargoCarrierChanger{
    domain.Trendyol:    ty,
    domain.Hepsiburada: hb,
    domain.Pazarama:    pz,
}
```

**N11 is not in the table.** There the carrier is not a separate action but a
field of the collection request, and only three logistics-company short codes are
accepted. There is no point in forcing an empty method — on a marketplace not in
the table, the button is simply not drawn.

### Whether the button appears is decided by the server

There is no condition mentioning a marketplace name on the desktop. Each adapter
turns its own rule into a capability declaration:

| Field | What it says |
|---|---|
| `CarrierChangeSupported` | Is it possible on this marketplace. If not, the button is not drawn |
| `CarrierChangeStatuses` | In which **local** statuses it can be changed |
| `CarrierChangeCooldown` | The period that must pass between two changes |

On all three marketplaces the permitted statuses are the same: `new` (New) and
`ready_to_ship` (Ready to Ship). The carrier of a package handed to the carrier
cannot be changed.

Why **local** status: no line like "if it is Hepsiburada" is written in the
interface. The declaration list is applied as it comes.

### The carrier-selection box

When the user presses "Change carrier" on a package, the box that opens shows the
following:

- At the top, the package's **current** carrier
- Below it, the carriers the marketplace permits, as a radio-button list
- The current carrier in the list with the text `(current)` and **not
  selectable**

Locking the current carrier prevents wasting the cooldown period for nothing:
reselecting the same carrier burns 5 minutes on Trendyol and nothing changes.

The list comes **from the marketplace**, it is not written by hand. If the
marketplace returns no carrier at all, the box says so and no request is sent.

In bulk actions, if the selection contains more than one marketplace, a
**separate** carrier choice is offered for each: if one marketplace's code is sent
to another's package, it is rejected.

### Trendyol

| | |
|---|---|
| Carrier list endpoint | none — the list is **fixed**, no request is sent to the marketplace |
| Change endpoint | `PUT /integration/order/sellers/{supplierId}/shipment-packages/{packageId}/cargo-providers` |
| Body | `{"cargoProvider": "<code>"}` |
| Cooldown | **5 minutes** |
| Package number | stays fixed |

Trendyol does not offer a package-specific carrier list, so the list is fixed in
the code:

```
TEXMP          Trendyol Express      PTTMP           PTT Kargo
YKMP           Yurtiçi Kargo         CEVAMP          Ceva Lojistik
ARASMP         Aras Kargo            UPSMP           UPS
SURATMP        Sürat Kargo           KOLAYGELSINMP   Kolay Gelsin
HOROZMP        Horoz Lojistik        DHLECOMMP       DHL eCommerce
```

**The five-minute rule is written verbatim in the documentation:** *"This
operation can only be done once in 5 minutes for a package."* The message shown to
the user states this period; writing fixed text like "try again shortly" would be
showing the wrong duration.

One more detail: **Trendyol reports the cooldown not with 429 but with 409 +
`RTE003`.** Looking at the status code is not enough, because the other 409s mean
"this carrier was not accepted" and what the user needs to do is different. For
this reason `RTE003` is searched for in the response body.

This endpoint was not in the Trendyol documents inside the project; it was
researched, confirmed from the official documentation, and the missing document
was written:
[kargo_firmasi_degistirme.md](../../../04-api/api_dokumantasyonlari/trendyol/siparis_entegrasyonu/kargo_firmasi_degistirme.md).

### Hepsiburada — there are TWO separate services

Here live use found a gap. On Hepsiburada a package **comes into existence only
after packaging has been done.** An unpackaged order has no package number — but
the carrier can still be changed, this time **by line ID.**

In the first writing there was only the package-number endpoint, and for an order
in "to be packaged" status it gave a "no package number" error. It was understood
that Hepsiburada has two separate services:

| Package status | Carrier list endpoint | Change endpoint |
|---|---|---|
| Packaged (has a package number) | `/packages/merchantid/{m}/packagenumber/{p}/changablecargocompanies` | `/packages/merchantid/{m}/packagenumber/{p}/changecargocompany` |
| Unpackaged (has only a line ID) | `/delivery/changeablecargocompanies/merchantid/{m}/orderlineid/{id}` | `/lineitems/merchantid/{m}/orderlineid/{id}/cargocompany` |

The body is the same at both endpoints: `{"CargoCompanyShortName": "..."}` →
`204`.

The endpoint choice is made with `hbKargoAnahtari()`: if there is a package
number, it uses that; if not, the first line ID. If both are empty, the action
cannot be done.

**Second fix:** for an unpackaged order the box said "the current carrier is not
yet assigned". That was wrong — Hepsiburada assigns a carrier to the order even
before packaging. There is no cargo **code** but there is a **carrier name**, and
it stands in the `items.cargoCompanyModel.name` / `.shortName` fields. It began to
be read; live, the carrier name was filled for 4 of the 4 Hepsiburada packages in
New status and for 2 of the 2 in Packaged status.

Hepsiburada does not report a cooldown.

### Pazarama — it RENEWS the package number

| | |
|---|---|
| Carrier list endpoint | `GET /sellerRegister/getSellerDelivery` |
| Change endpoint | `PUT /order/update-packages` |
| Package identification | **by line IDs**, not by package number |
| Cooldown | not reported |

Pazarama's one exception is this: **when the request is sent, the package number
changes.** The documentation says verbatim: *"when the request is sent again the
package number is updated and the previous number is deleted, thus completing the
operation."* On Trendyol and Hepsiburada the number stays fixed; Pazarama is the
only exception.

The response gives the new number (`shipmentPackageDtos[].packageNumber`). If it
is not read and written to our record, the package stays with a dead number and
later actions do not match.

### Error codes — three separate ones, because the user must do something
different

```
cargo.carrier_rejected          ->  choose another carrier
cargo.change_too_soon           ->  WAIT with the same choice
cargo.marketplace_unreachable   ->  try later
```

If a single message were given, the user would do the wrong thing: change the
carrier when they should wait, or wait when they should change the carrier.

How the classification is done:

| Marketplace response | Error code | What it tells the user |
|---|---|---|
| `429`, or `409` + `RTE003` | `cargo.change_too_soon` | "The carrier of the same package can be changed once every 5 minutes" |
| `409` or `400` | `cargo.carrier_rejected` | "This carrier was not accepted by Trendyol. You can choose another carrier from the list" |
| HTTP status could not be read (network, timeout, circuit breaker) | `cargo.marketplace_unreachable` | "Trendyol could not be reached. Please try again shortly" |
| Other status codes | `cargo.marketplace_unreachable` | "Trendyol did not accept the request (503). Please try again shortly" |

The desktop shows the three codes in three different colors and with three
different pieces of guidance. The wait-period message comes **from the
declaration**; it is not fixed text, whatever number of minutes the marketplace
says is what is written.

In a bulk action the result is shown per package: if one package was rejected and
another went through, which one did what is written separately.

---

## 7 · Live measurement

The numbers in the panel before starting the work and after finishing:

| Marketplace | Cancelled before → after | Returned before → after |
|---|---|---|
| Trendyol | 2 → 2 | 1 → 1 |
| Hepsiburada | 0 → 0 | **0 → 1** |
| N11 | 0 → 0 | 0 → 0 |
| Pazarama | 0 → 0 | 0 → 0 |

The only number that changed is Hepsiburada's Returned, and that is what should
have changed: when the `/undelivered` endpoint was added the closed package
appeared. Trendyol's numbers did not change because they were already correct.

N11's and Pazarama's zeros **say nothing:** those two marketplaces have no orders
at all in this setup (Hepsiburada 384, Trendyol 236, N11 0, Pazarama 0). Their
mappings have been verified only with mock-server tests; live verification will be
done when those sellers are connected.

The carrier change was tried live on Trendyol and Hepsiburada, and it changed in
the marketplace panel too. On a repeated attempt the rate-limit message appeared.

---

## 8 · Layer placement

No new mechanism was invented; existing patterns were used.

| Layer | What was added |
|---|---|
| `domain/` | `missing_package.go` — the rule for a lost package counting as cancelled |
| `application/port.go` | `ClaimFetcher`, `CargoCarrierChanger`, `CargoCarrier`, `PackageStatusReport` outbound ports; three cargo fields on `Capabilities` |
| `application/command/` | `change_carrier_handler.go`; the return window and lost-package detection inside `sync_orders_handler.go` |
| `infrastructure/marketplace/` | `kargo_degistirme.go` (common error classification) + each of the four adapters' own endpoints |
| `infrastructure/postgres/` | `ApplyStatusReports`, `MarkMissing` |
| `migrations/` | `004_add_claim_deadline`, `005_add_missing_since` |
| `desktop/` | the carrier-selection box, the three-way error display, the return response-deadline row |

Two rules were kept:

- **The adapters do not import each other.** The only thing in common is the error
  classification, and that too is independent of the marketplace.
- **Optional capabilities are declared not by type check but by the `module.go`
  table.** The `carrierChangers` and `claimFetchers` tables are the single place to
  read.

---

## 9 · Context and code

| | |
|---|---|
| Context | `Order Management` |
| Aggregate | `Order`, `Package`, `OrderLine` |
| Schema and tables | `orders.orders`, `orders.packages`, `orders.order_lines`, `orders.sync_cursors` |
| New columns | `packages.claim_deadline`, `packages.missing_since` |
| Mechanism | optional outbound port · capability declaration · separate sync cursor · circuit breaker · rate limit |

---

## 10 · Applied decisions

- [ADR-0005](../../../02-architecture/adr/en/0005-katmanlar.md) layers and
  dependency direction
- [ADR-0006](../../../02-architecture/adr/en/0006-port-yerlesimi.md) port and
  adapter placement; each adapter carries its own rule in its own file
- [ADR-0019](../../../02-architecture/adr/en/0019-idempotency.md) the harmlessness
  of the overlap margin and of re-pulling
- [ADR-0023](../../../02-architecture/adr/en/0023-senkronizasyon.md) the
  return/cancellation claim in the 60-second closed order cycle
- [ADR-0036](../../../02-architecture/adr/en/0036-guvenlik-tabani.md) record
  ownership — the carrier-change query works with the seller identity
- [ADR-0040](../../../02-architecture/adr/en/0040-use-case-yerlesimi.md) use case
  placement — carrier change is in `command/` because it writes
