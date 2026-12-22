# Production Report and Procurement Report

- **Date:** 2026-12-12
- **Screen:** Items Management › Stock In/Out › Production Report · Procurement Report
- **OpenSpec change:** `14-hareket-gecmisi`

## What they do

Two reports read the same ledger with two separate questions.

| Report | Question | Which rows |
|---|---|---|
| **Production Report** | What we produced, what it cost | Those with entry type `Production` |
| **Procurement Report** | What we bought, at what cost | Those with entry type `Procurement` |

A row does not appear in both. What distinguishes them is not the item's bill of
materials, but the **entry type** selected while entering the stock.

**The opening movement is in neither.** Opening is not a purchase, it is the ledger's
starting point.

Both screens use the same skeleton, only two columns differ: in production
`Production cost`, in procurement `Unit price`.

## Filters

| Filter | In which report |
|---|---|
| **SELLER** | both |
| **ITEM** | both — `(all items)` default |
| **SEARCH** | both — item name, stock code or barcode |
| **START / END** | both — from the calendar |
| **SHIPMENT TYPE** | both — `(all)` · `Single stock entry` · `Bulk shipment` |
| **PRODUCTION PERSONNEL** | only in production |
| **Show undone** | both — default off |

When `Show undone` is off, undone records are not in the list: an undone production is
counted as not having happened. The same job as the box in the movement history.

## Columns

| # | Column | What it shows |
|---|---|---|
| 1 | **Shipment no** | `SVK-8D142E9F`. The number of rows coming from the same shipment is **the same**. |
| 2 | **Date** | The shipment date. |
| 3 | **Item name** | The produced or purchased item. |
| 4 | **Stock code** | The item's code. |
| 5 | **Quantity** | The quantity of that entry. |
| 6 | **Unit** | The item's unit. |
| 7 | **Production cost / Unit price** | The value **frozen** on top of the record itself — not the item's current value today. |
| 8 | **Total cost** | Quantity × unit cost. |
| 9 | **New current stock** | The on-hand quantity **after** this entry. |
| 10 | **Note** | A free note. |
| 11 | **Shipment type** | `Single stock entry` or `Bulk shipment`. |
| 12 | **Operations** | `View Detail`. |

### Why shipment no is the first column

The number of rows coming from the same shipment is the same. The only thing that
carries the information "these came out of a single shipment" is this number, and it is
also what connects the two screens — the report and the Shipments list — to each other.

### Why new current stock is inside the row

This column is not the row's own quantity, but the **running total** up to that point.
The user reads the question "how many did I have left after this entry" on the row. The
screen cannot do that calculation, the whole ledger needs to be summed.

### Why the cost is frozen

The item's production cost today can change. Last month's production was done with last
month's cost and the report has to show that. Each record carries its own cost on top of
it.

In the production report the unit cost is **editable**: money touches no balance, it can
be corrected freely. Quantity is not editable — quantity is the subject of the movement
in the ledger and its correction is made with a reversing entry.

## Total strip

Below the table two totals stand: **total quantity** and **total cost**.

These totals are the total of **all** the rows matching the filter, not only of that
page. The user reads the question "how much did we produce this month" without turning
the page.

## View Detail — production detail

In the production report every row has a `View Detail` button. The window shows that
production's **frozen bill of materials**.

| Column | What it shows |
|---|---|
| **Component** | The item or group in the bill of materials. |
| **Per unit in the bill of materials** | `0.25 sheet` — in terms of the selected measure. |
| **Consumed in this production** | Per unit × produced quantity. |
| **The component's current stock** | That item's current quantity, **in terms of the measure**. |

The window is **read-only** and so by its structure: it carries no write path. No number
shown here changes the actual stock on the Actual Items page.

The current stock is shown **in terms of the measure**. If the bill of materials says
`0.25 sheet`, showing its stock as `5 reams` would be putting two incomparable numbers
side by side. Each item's stock is converted to its own measure:

| Measure | Conversion |
|---|---|
| **The item's own unit** | no conversion, the balance itself |
| **Total in Terms of the Main Item** | the current result of that formula |
| **An attribute** | balance × the attribute's value |

If an item's formula cannot be read, zero is returned for that row. A single item's
faulty formula does not bring down the whole window.

## Context and code

| | |
|---|---|
| Context | `Katalog` · `İş ortakları` (supplier name, via gateway) |
| Aggregate | `ProductionRecord`, `StockMovement`, `StockDocument` |
| Value object | `Quantity`, `Money`, `ComponentBasis` |
| Schema and tables | `catalog.production_records`, `catalog.production_components`, `catalog.stock_movements`, `catalog.stock_documents`, `catalog.items`, `catalog.item_attributes` |
| Mechanism | running stock total · filter-matching total · frozen bill of materials copy · formula resolution · pagination |
| Desktop | `reportpage` · `productiondetaildialog` |

## Applied decisions

- [ADR-0041](../../../02-architecture/adr/en/0041-katalog-kalem-modeli.md) ledger, frozen bill of materials copy
- [ADR-0040](../../../02-architecture/adr/en/0040-use-case-yerlesimi.md) report queries under `query/`
- [ADR-0036](../../../02-architecture/adr/en/0036-guvenlik-tabani.md) record ownership — the report does not work without the seller identity
- [ADR-0029](../../../02-architecture/adr/en/0029-test-stratejisi.md) end-to-end test with real PostgreSQL
