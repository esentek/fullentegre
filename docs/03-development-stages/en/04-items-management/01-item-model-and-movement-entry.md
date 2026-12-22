# Item Model and Movement Entry

- **Date:** 2026-12-07
- **Screen:** Items Management (Add New Item · Items · Movement Entry)
- **OpenSpec change:** `10-katalog-kalem-modeli`

## What was requested

The "Component and product management" screens from the old system were to be
moved into the new system. The old design would be preserved but its scope split:
the item itself into Catalog, the product's marketplace fields into Listing.

Three screens were requested. **Add New Item**: the definition of everything that
enters the shop — stock name, stock code, barcode, unit, initial quantity, type,
plus a "what is it made of" box. **Items**: the list of what has been added.
**Movement Entry**: in place of the "Add Stock" button that stood on every row in
the old system, a single stock document screen — a supply company brings ten items
at once and there is a single delivery note in hand; finding and entering those ten
items one by one was not wanted.

In the old system there was only inbound; outbound was also requested (scrap
happens, goods get damaged). An `(i)` icon with an explanation was requested next to
every field. The "what is it made of" box was requested to be very flexible.

## What was done

- **Item is a single record type.** Raw material, semi-finished good and component
  are not separate tables. Which one it is comes out of its place in the component
  graph; there is no separate field.
- **Quantity is stored nowhere.** On-hand quantity is the sum of movements. This way
  a "the quantity column and the movements do not agree" situation cannot occur.
- **Three old fields are now derived:** "resale or made of components" = is there a
  component line, "raw material or semi-finished" = place in the graph, "initial
  quantity" = an opening movement.
- **The stock document screen carries four kinds:** Goods Receipt · Issue · Scrap ·
  Count. The kind determines the direction of the rows and which fields are asked.
  Instead of two checkboxes there is a kind selection: if both could be checked, the
  same document would have both incoming and outgoing goods and that document would
  explain nothing. Count is the single exception and the kind resolves it too.
- **A common supplier** is placed on all rows; a row can carry its own supplier and
  the selection above no longer overrides it.
- **Production is not a separate screen.** When goods are received for an item that
  has a bill of materials, its components are computed from the bill of materials and
  deducted; the user does not enter the component quantities. What will be deducted is
  listed on screen before saving.
- **No record is corrected or deleted.** An incorrectly entered document is closed
  with a single reversing document; the old document stays in place and the sum of the
  two documents comes out zero.
- **Negative balance is allowed, and is flagged.** Confirmation is asked before
  saving. If it were blocked, the user could not record work they actually did and
  would open a fabricated goods receipt document.
- **The item screen is a window, not a page.** It opens from three doors (menu, bill
  of materials row, document row) and can be reopened from within itself — bag ›
  bobbin › granule. There is a path bar at the top; when an inner window is cancelled,
  what was entered in the form above is not lost.
- **Every field has an `(i)` explanation** and it teaches the model: why the unit
  cannot be changed, why initial quantity is not a field on the item.

## Context and code

| | |
|---|---|
| Context | `Katalog` · `İş ortakları` (supplier list, via gateway) |
| Aggregate | `Item`, `ComponentLine`, `StockDocument`, `StockMovement`, `ProductionRecord` |
| Value object | `Quantity` (`int64` scaled 10⁻⁶), `Money` (10⁻⁴), `ItemType`, `MovementKind`, `MovementReason` |
| Schema and tables | `catalog.items`, `catalog.item_attributes`, `catalog.component_lines`, `catalog.units`, `catalog.brands`, `catalog.stock_documents`, `catalog.stock_movements`, `catalog.production_records`, `catalog.production_components` |
| Mechanism | migration · gateway · pagination · reversing entry · frozen bill of materials copy |
| Desktop | `itemeditdialog` · `recipetree` · `itemlistpage` · `stockdocumentpage` |

## Numeric precision

Quantity is `numeric(18,6)`, price is `numeric(18,4)`. The old schema's
`numeric(14,3)` is not enough: 420 kg / 18,000 units = 0.0233 kg/unit, three decimal
places round to 0.023 and over 18,000 units 5.4 kg slips.

On the Go side there is no `float64`; `Quantity` and `Money` are scaled `int64`.
`domain/` does not import any third-party library (ADR-0005), so a decimal library
cannot get in either.

## Applied decisions

- [ADR-0041](../../../02-architecture/adr/en/0041-katalog-kalem-modeli.md) item model, nine contexts
- [ADR-0040](../../../02-architecture/adr/en/0040-use-case-yerlesimi.md) command / query separation, one use case per file
- [ADR-0038](../../../02-architecture/adr/en/0038-yetkilendirme-modeli.md) `panel.urun` permission, `/catalog` row in the `guards` table
- [ADR-0037](../../../02-architecture/adr/en/0037-kod-ve-belge-dili.md) schema in English, comments in Turkish
- [ADR-0036](../../../02-architecture/adr/en/0036-guvenlik-tabani.md) record ownership — no query works by `id` alone
- [ADR-0035](../../../02-architecture/adr/en/0035-api-sozlesmesi.md) openapi.yaml, 22 endpoints
- [ADR-0029](../../../02-architecture/adr/en/0029-test-stratejisi.md) real PostgreSQL via testcontainers
- [ADR-0025](../../../02-architecture/adr/en/0025-dogrulama.md) `pkg/httpserver.Serve[I,O]`
- [ADR-0017](../../../02-architecture/adr/en/0017-migration.md) one schema per module
- [ADR-0016](../../../02-architecture/adr/en/0016-veritabani.md) no SELECT into another schema
- [ADR-0012](../../../02-architecture/adr/en/0012-gateway.md) supplier list via gateway
- [ADR-0006](../../../02-architecture/adr/en/0006-port-yerlesimi.md) port placement
- [ADR-0005](../../../02-architecture/adr/en/0005-katmanlar.md) `domain/` sees no third party
- [ADR-0004](../../../02-architecture/adr/en/0004-modul-siniri.md) module tree and composition root

## To check in the application

The correctness of the calculation was proven by automated test
(`uctan_uca_test.go`: two scenarios, real PostgreSQL). The machine does not say the
buttons are wired up; the sequence below is walked through once in the application.

**1 · Menu**
In the sidebar, `Kalem ve Ürün Yönetimi` opens, with `Kalemler Yönetimi` under it,
and three items under that. When the sidebar is collapsed and reopened the icons
stay in place.

**2 · Add New Item**
The window opened from the menu does not join the page stack (the page behind it
does not change). If there is more than one seller, which one it belongs to is asked.
With four required fields empty, Save does not work and the missing field is flagged.
Hovering over the `(i)` icons shows the explanation.

**3 · What is it made of**
With `+ Existing Item` a component is searched for and selected, the unit comes from
the component and turns grey. `+ New Item` opens an exact copy of the same window and
the path bar appears at the top. When the inner window is cancelled the information in
the form above stays. Clicking a row opens the lower level, the lower level's quantity
cannot be edited, and the `›` at the end of the row opens that item's own window.

**4 · Items list**
The seller selection comes in pre-filled. When per-page is changed to 20/50/100 the
list is re-fetched. As the filter is typed the counter shows the filtered total.
`Edit` opens the item window, `Movement Entry` opens the document screen with that
item.

**5 · Movement Entry**
When the kind is changed the fields above change (on a scrap document the supplier and
delivery-note boxes disappear). When a common supplier is selected it is placed on the
standing rows; when a row's supplier is changed by hand, the selection above no longer
overrides it. When an item with a bill of materials is added, a "to be deducted" text
appears in the lower row and updates as the quantity is typed. On a scrap document,
when `Other` is selected the reason note opens.

**6 · Going negative**
When an outbound larger than on-hand is entered, a warning appears before saving; once
confirmed the record completes and the item appears in the list with a negative mark.
When a goods receipt document is saved the mark goes away.

**7 · Reversing document**
A saved document appears in the list; after `Close with Reversing Document` it stays
marked as `closed` and the balances return to their former state. The same document
cannot be closed a second time.

**8 · Movement history**
When an existing item is opened to be corrected, the `MOVEMENT HISTORY` box below
appears; the same item's receipts from two suppliers are in the list with date and
price. When adding a new item this box does not appear at all.

---

## 2026-12-12 · Screens were split, production stopped deducting components

**OpenSpec change:** `12-ana-kalem-icerigi` · `13-kalem-ekranlari` · `14-hareket-gecmisi`

**What was requested:** Items Management was split into six screens and the
component-consumption behavior of production entry was removed. This file is the
record of the first three screens; the full state of today is in the `02`–`10`
numbered files in the same folder.

**WHAT CHANGED**

- **Production no longer deducts components.** The "Production is not a separate
  screen" item above is void. Receiving goods for an item that has a bill of
  materials is no longer automatically counted as production; it is explicitly asked
  `Procurement or Production`, and in both cases component stock does not change. The
  bill of materials freezes on top of the record only **representatively**. The
  reason: an item having a bill of materials does not mean we produce it on every
  receipt — we also buy the same good ready-made. Actual deduction will happen when an
  order arrives.
- **Items were split in two.** `Main Items` (groups and totals) and `Actual Items`
  (counted items) are separate pages. A main item is not an item: it has no stock
  code, no unit, no balance.
- **The Movement Entry screen was renamed `Bulk Shipment Entry`** and split into two
  tabs: `New Shipment` · `Shipments`.
- **A single-item stock in/out page was added.** It opens from the `Operations` menu
  of a row in the Actual Items list.
- **Two reports were added:** `Production Report` and `Procurement Report`.
- **Movement history became a tab of the item form**, with `Detail` · `Edit` ·
  `Undo` buttons per row.
- **A measure selection was added to the bill of materials row:** the item's own unit
  · total in terms of the main item · an attribute of the item.

**WHAT DID NOT CHANGE**

- Item is a single record type.
- On-hand quantity is stored nowhere; it is the sum of movements.
- No movement is deleted or corrected; it is closed with a reversing entry.
- Negative balance is allowed, confirmation is asked, it is flagged in the list.
- The item screen is a window; it can be reopened from within itself.
- Numeric precision: quantity `numeric(18,6)`, price `numeric(18,4)`, scaled `int64`
  on the Go side.

**Context and code:** `Katalog` · `catalog.items` · `catalog.item_groups` ·
`catalog.stock_documents` · `catalog.stock_movements` ·
`catalog.production_records` · `catalog.production_components` ·
`catalog.component_lines`

**Decisions:** [ADR-0041](../../../02-architecture/adr/en/0041-katalog-kalem-modeli.md)
item model · [ADR-0040](../../../02-architecture/adr/en/0040-use-case-yerlesimi.md)
use case placement · [ADR-0036](../../../02-architecture/adr/en/0036-guvenlik-tabani.md)
record ownership
