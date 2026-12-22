# Bulk Shipment Entry

- **Date:** 2026-12-12
- **Screen:** Items Management › Stock In/Out › Bulk Shipment Entry
- **OpenSpec change:** `10-katalog-kalem-modeli` · `11-ambalaj-carpani` · `14-hareket-gecmisi`

## What it does

Writes all the items that arrive in a single delivery to the ledger with a single save.

Why it exists: the supply company brings ten items at once and there is a single
delivery note in hand. In the old system there was an `Add Stock` button next to every
row and the ten items had to be found and entered one by one. Here supplier, date and
delivery-note number are written once at the top, and ten rows are entered below.

## Two tabs

```
┌─ Yeni Sevkiyat ─┬─ Sevkiyatlar ─┐
│                 │               │
│  entry form     │  saved        │
│                 │  shipments    │
└─────────────────┴───────────────┘
```

## New Shipment tab

### Header

Five fields stand on a single card.

| Field | What is written |
|---|---|
| **SELLER** | Whose shipment it is. |
| **DOCUMENT KIND** | `Goods Receipt` · `Issue` · `Scrap` · `Count`. |
| **DATE** | Selected from the calendar. |
| **SUPPLIER** | The common supplier. The last item of the list is `+ Add new supplier…`. |
| **DELIVERY NOTE NO** | The number of the paper in hand. |
| **COUNTED BY** | Only on a count document. Who counted. |

`Issue` and `Scrap` are **closed for now**: the reason list and balance control on this
screen are not yet complete. They are done from the single-item issue screen.

#### What the document kind changes

The kind determines the **direction** of the rows and which fields are asked.

| Kind | Direction | Asked in header | Asked in row |
|---|---|---|---|
| **Goods Receipt** | inbound | supplier, delivery note | purchase price |
| **Issue** | outbound | — | reason |
| **Scrap** | outbound | — | reason |
| **Count** | both at once | counted by | counted quantity |

Instead of two separate boxes (`inbound` / `outbound`) there is a kind selection. If
both could be checked, the same document would have both incoming and outgoing goods and
that document would explain nothing. Count is the single exception and the kind resolves
it too: in a count some items come out over, some short.

#### Common supplier

The supplier selected at the top is placed on all rows. When a row's supplier is changed
by hand, the selection above **no longer overrides that row**. Goods arriving from two
suppliers on the same delivery note is possible.

### SHIPMENT ITEMS

There are two buttons:

- **+ Existing Item Entry** — the item picker opens, searched and selected.
- **+ New Item Entry** — a new item is defined at that moment and placed on the row.

On a goods receipt document the row's columns:

`Item` · `Quantity` · `Unit` · `Purchase price` · `Total cost` ·
`Supplier barcode` · `VAT %` · `Brand` · `Supplier` · `Description` · (delete)

`Total cost` is not written by hand: it is computed live on the row as quantity ×
purchase price. The user does no arithmetic.

On a count document the columns change: `In the ledger` · `Counted` · `Difference`.

### Bill of materials warning

When an item with a bill of materials is added to a row, a strip appears below:

```
Representative consumption per the bill of materials (NOT deducted from stock):
  A4 Paper 25 sheets  ·  35cm Bag Bobbin 30 Kilogram
```

These numbers are **information**. When saved, the on-hand quantity of the components
does not change. The strip only says "this much component will be counted as having
gone".

Formerly it actually was deducted and the strip said `to be deducted`. That behavior was
reverted: an item having a bill of materials does not mean we produce it on every entry.

### Saving

At the bottom, on a fixed strip, `Save Shipment` stands. If the save is successful, a
`Shipment saved` text appears above the button — no window opens.

Validation errors are written with the row number:
`row 3 quantity was not entered: Navigator A4 Ream`.

If going negative, confirmation is asked before saving.

## Shipments tab

The list of saved shipments. At the top a filter card, below it a single table.

### Filters

`SHIPMENT NO` · `START` · `END` · `DOCUMENT KIND` · `SUPPLIER` ·
`DELIVERY NOTE NO`

The filters work **in the drawing**, they do not go to the server: the list is already
in hand and fifty records per page come back. Going to the server on every keystroke
would make the list flicker.

### Columns

| Column | What it shows |
|---|---|
| **Shipment no** | `SVK-8D142E9F`. The same number is shown in reports. |
| **Date** | The shipment date. |
| **Document kind** | `Goods Receipt`, `Count`… |
| **Supplier** | The supplier's name. |
| **Delivery note** | The delivery-note number. |
| **Shipment item** | `2 items`. |
| **Operations** | `Details` and `Undo`. |

The list shows **only the ones entered from this screen**. Single-item stock entries
also open a shipment in the ledger; if they appeared in this list, "my shipments" would
fill with single-row records and the list would become useless.

### Details

Opens the shipment's rows in a window. The columns are the same as in the reports:
`Item name` · `Stock code` · `Quantity` · `Unit` · `Unit price` · `Total cost`.

### Undo

A shipment is **not deleted, it is undone.** A second shipment carrying the reverse of
its rows is written: the old shipment stays in place, the sum of the two comes out zero
and the balance corrects itself on its own.

An undone row appears faded and the `Undo` button is disabled. An undo shipment cannot
be undone either.

**There is no update** and this is deliberate: a saved shipment is not corrected.
Changing its rows would mean silently changing a past balance. An incorrectly entered
shipment is undone and the correct one is entered again; both records stay in the ledger.

## Context and code

| | |
|---|---|
| Context | `Katalog` · `İş ortakları` (supplier and brand, via gateway) |
| Aggregate | `StockDocument`, `StockMovement`, `ProductionRecord`, `Item` |
| Value object | `Quantity`, `Money`, `DocumentKind`, `MovementReason` |
| Schema and tables | `catalog.stock_documents`, `catalog.stock_movements`, `catalog.production_records`, `catalog.production_components` |
| Mechanism | reversing document · frozen fields · `entry_source` distinction (`single` / `bulk`) · negative balance confirmation |
| Desktop | `stockdocumentpage` · `itempickerdialog` · `itemeditform` |

## Applied decisions

- [ADR-0041](../../../02-architecture/adr/en/0041-katalog-kalem-modeli.md) ledger, reversing document, frozen bill of materials copy
- [ADR-0040](../../../02-architecture/adr/en/0040-use-case-yerlesimi.md) command / query separation
- [ADR-0036](../../../02-architecture/adr/en/0036-guvenlik-tabani.md) record ownership
- [ADR-0025](../../../02-architecture/adr/en/0025-dogrulama.md) validation in one place
- [ADR-0017](../../../02-architecture/adr/en/0017-migration.md) `entry_source` column via migration
