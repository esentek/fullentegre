# Resale item type

- **Date:** 2026-12-12
- **Screen:** Items Management (Add New Item · Main Items · Actual Items)
- **OpenSpec change:** `15-al-sat-kalem-turu`

## What was requested

The item type carried three values: production component, fulfillment consumable,
operating supply. A good bought ready-made and sold directly — diapers, wet wipes, soap
— fit none of these three and was recorded as a "production component".

A fourth type was requested. First the name `commercial good` was proposed and not
liked; because the other three end in "component", it made the list inconsistent.
`Resale good` was chosen.

The filter layout of the two lists was also requested: the filters would be gathered in
a single box, the seller would stand apart at the top edge of the box, and inside it the
order would be main item → component type → search. On the Main Items page there was no
type filter at all; one would be added.

## What was done

- **A fourth type was added:** `Resale good` (`resale_good`). The order on screen is
  production · resale · fulfillment · operating.
- **Type no longer restricts any field.** A resale good can have a bill of materials
  too: sticking a label on the incoming good, tying a string, or combining two goods is
  a bill of materials row. Writing a bill of materials does not change the type.
- **"Resale good" and "item without a bill of materials" were separated.** The two were
  being confused. Type says where the cost lands; the existence of a bill of materials
  says whether the item is produced. The spec, glossary and screen hint write this
  explicitly.
- **A type filter was added to the Main Items page.** Type is not a field of the main
  item itself; the filter brings in groups that have **at least one** item of that type
  under them. The filter is in SQL and in the same query as the pagination — if it were
  filtered in the application, the counter and page would break.
- **The filter card of the two lists was reorganized.** The seller was moved to the
  strip at the top edge of the card; the seller is not a filter, it says which ledger is
  open. The type box was moved in front of the search and its label became
  `COMPONENT TYPE` — formerly it was on the far right, after the search.
- **The type names on the main item correction page were fixed.** They said "Fulfillment
  Material" and "Operating Material"; the server returns "Fulfillment Component" and
  "Operating Component" and the same type appeared with two names on two screens.
- **Existing items were not migrated.** The migration did not change the type of any
  row. In practice no data to migrate turned up either: before the fourth type was
  added, there was no item in the system thought of as resale. The rule stands going
  forward — automatic guessing was refused, because "let an item without a bill of
  materials be resale" is wrong: a bobbin bought from outside has no bill of materials
  either but goes inside the product.

## Context and code

| | |
|---|---|
| Context | `Katalog` |
| Value object | `ItemType` (four values) |
| Schema and tables | `catalog.items` (`ck_items_type` constraint), `catalog.item_groups` |
| Mechanism | migration · group filter with `EXISTS` · type text from a single source |
| Backend | `domain/item_type.go` · `application/response.go` (`ItemTypeText`, new `ItemTypeDescription`) · `application/port.go` · `query/list_item_groups_handler.go` · `postgres/item_repository.go` · `openapi.yaml` |
| Desktop | `itemeditform` · `itemlistpage` · `itemgrouppage` · `itemgroupdetailpage` |

## Applied decisions

- [ADR-0042](../../../02-architecture/adr/en/0042-al-sat-kalem-turu.md) resale
  item type — written together with this change
- [ADR-0041](../../../02-architecture/adr/en/0041-katalog-kalem-modeli.md) item
  model; two of its items were moved to ADR-0042, the rest remain in force
- [ADR-0040](../../../02-architecture/adr/en/0040-use-case-yerlesimi.md) command
  / query separation
- [ADR-0037](../../../02-architecture/adr/en/0037-kod-ve-belge-dili.md) code name
  in English (`resale_good`), narration in Turkish
- [ADR-0036](../../../02-architecture/adr/en/0036-guvenlik-tabani.md) record
  ownership — both filters work with the seller identity
- [ADR-0035](../../../02-architecture/adr/en/0035-api-sozlesmesi.md) `openapi.yaml`
  enum and the new `item_type` parameter
- [ADR-0029](../../../02-architecture/adr/en/0029-test-stratejisi.md) group
  filter test with real PostgreSQL
- [ADR-0025](../../../02-architecture/adr/en/0025-dogrulama.md) an undefined type
  is refused in one place
- [ADR-0017](../../../02-architecture/adr/en/0017-migration.md) `014_item_type_resale_good`

## Verification

| What | Result |
|---|---|
| Migration | `schema_migrations_catalog` = 14, dirty = false; the constraint carries the four values |
| Go tests | `./modules/catalog/... ./cmd/server/...` exit 0 |
| Screen tests | 32 passed, 0 failed |
| Live end-to-end | 26 checks, all passed |

Verified in the live test: an item is opened with the resale type and `item_type_text`
returns `Resale Good` · writing a bill of materials does not change the type · when a
stock entry is made the component in the bill of materials is not deducted · an undefined
type returns 400 · the item list's type filter filters correctly in both directions ·
the main item filter works with the "at least one item" rule · pagination and total do
not break with the filter · it appears in the procurement report, not in the production
report.

## Left open

One item was left out of scope and deliberately: **the `panel.urun` permission opens
item and product together.** To separate the warehouse worker from the catalog worker,
the permission should be split in two (`panel.stok` + `panel.urun`). It was discussed,
not taken into this change.
