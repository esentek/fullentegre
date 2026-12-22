# Stock in and out (single item)

- **Date:** 2026-12-12
- **Screen:** Actual Items › Operations › Make Stock Entry / Make Stock Issue
- **OpenSpec change:** `13-kalem-ekranlari` · `14-hareket-gecmisi`

## What it does

Writes an entry or issue to a single item's stock. The item comes in already selected;
seller, document kind and date are not asked again.

It does not take the place of the Bulk Shipment Entry screen. That screen is for the ten
items that arrive in a single delivery; this page is for a single item and is the
shortest path.

## Two modes, one page

Entry and issue use the same skeleton, only the fields asked change. In issue the
purchasing information (supplier, cost, link, VAT) **does not appear at all**: in an
issue there is no purchasing.

## Stock Entry

| Field | What is written |
|---|---|
| **Shipment date** | The day the goods arrived. |
| **Entry type** | `Procurement` or `Production`. |
| **Stock quantity to add** | In the item's own unit. |
| **Supplier name** | Required in procurement. If not in the list, created at that moment with `Add new supplier`. |
| **Supplier brand** | From the list or in place. |
| **Supplier barcode** | The code written on the goods' box. |
| **Unit cost** | The unit price paid in procurement. |
| **Production cost** | Applies in production. If left empty the item's default is used. |
| **Purchase link** | The supplier's product page. |
| **VAT rate** | This entry's rate. If the invoice shows a different rate it is changed here. |
| **Delivery note number** | The number of the paper in hand. |
| **Description** | A free note. |

### Why entry type is asked

This question is this screen's most important field.

Formerly it was not asked: making an entry for an item that has a bill of materials was
automatically counted as production and the components were deducted. This was wrong. An
item having a bill of materials does not mean we **produce** it on every entry — we
produce the same bag ourselves one day, buy it ready-made another.

Now it is explicitly asked and the result of the two answers differs:

| Entry type | What happens | In which report |
|---|---|---|
| **Procurement** | Stock increases. Unit cost is the purchase price. | Procurement Report |
| **Production** | Stock increases. Unit cost is the production cost. The bill of materials freezes to the ledger representatively. | Production Report |

**In both, component stock does not decrease.** Component consumption happens when an
order arrives; this screen only adds stock.

The default is `Procurement`: if the question was not asked, stock is only added and no
one's component is silently reduced.

## Stock Issue

| Field | What is written |
|---|---|
| **Shipment date** | The day the issue occurred. |
| **Quantity to issue** | In the item's own unit. |
| **Reason** | From the closed list. |
| **Free note** | Opens when `Other` is selected. |
| **Description** | A free note. |

### Why the reason is a closed list

Scrap analysis has to answer the question "which reason do we lose the most to". In free
text the same reason is entered in five spellings and cannot be grouped.

Reasons: `Sale`, `Waste`, `Scrap`, `Sample`, `Torn`, `Defective`, `Machine fault`,
`Expired`, `Internal use`, `Damaged`, `Other`.

When `Other` is selected the free note box opens; that is the single escape hatch.

## Going negative

When an issue larger than on-hand is entered, the record is **not refused**,
confirmation is asked. Once confirmed the record completes and the item appears in the
list with a negative mark.

Why it is not blocked: if work that was actually done cannot be recorded, the user opens
a fabricated goods receipt document and that document permanently corrupts the ledger. A
negative balance is not an error, it is the mark of an unentered inbound movement. When
the entry is written the mark goes away on its own.

## After saving

When the record completes:

- A movement row is written to the ledger.
- A **shipment record** is opened and gets an `SVK-` number. The shipment type is
  `Single stock entry`.
- The entered supplier, brand, barcode, cost, link and VAT are also written onto the
  item — so that the boxes do not come in empty on the next entry. Low stock threshold,
  item attributes, item bill of materials and the total quantity formula are **not
  affected** by this write.
- The row appears in the relevant report: if `Procurement`, the Procurement Report; if
  `Production`, the Production Report.

## Context and code

| | |
|---|---|
| Context | `Katalog` · `İş ortakları` (supplier and brand, via gateway) |
| Aggregate | `StockDocument`, `StockMovement`, `ProductionRecord`, `Item` |
| Value object | `Quantity`, `Money`, `MovementKind`, `MovementReason` |
| Schema and tables | `catalog.stock_documents`, `catalog.stock_movements`, `catalog.production_records`, `catalog.production_components`, `catalog.items` |
| Mechanism | frozen fields · frozen bill of materials copy · negative balance confirmation |
| Desktop | `itemmovementpage` |

## Applied decisions

- [ADR-0041](../../../02-architecture/adr/en/0041-katalog-kalem-modeli.md) ledger, frozen fields
- [ADR-0040](../../../02-architecture/adr/en/0040-use-case-yerlesimi.md) command / query separation
- [ADR-0036](../../../02-architecture/adr/en/0036-guvenlik-tabani.md) record ownership
- [ADR-0025](../../../02-architecture/adr/en/0025-dogrulama.md) validation in one place
- [ADR-0012](../../../02-architecture/adr/en/0012-gateway.md) supplier and brand list via gateway
