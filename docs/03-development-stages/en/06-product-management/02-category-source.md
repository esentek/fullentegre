# Category source

- **Date:** 2026-12-12
- **Screen:** Product Categories · Single Add Product
- **OpenSpec change:** `17-urun-kategorisi`

## What was requested

A category is needed to add a product, but building the category tree by hand both takes
a long time and leaves mapping to the marketplace as a separate job. What was requested
is that the system category be directly the Trendyol category, and that the categories of
the other marketplaces come from a ready mapping table.

The two sources would stand together and one would be open: a `Category Settings` button
would come to the Categories page, and the window opened from it would make the user
choose between "FullEntegre Smart Category Service" and "FullEntegre System Category".
Because the tree can be more than twenty thousand categories, it would not be carried
whole; it would be browsed level by level. When the source cannot be reached, an explicit
error would appear rather than an empty table and in that moment a product could not be
added.

## What was done

- The Categories page turned into two states of a single screen: in system mode the old
  tree view, in smart mode a table browsed level by level.
- A `Category Settings` button came to the top right. The window that opens shows the two
  sources each with a sentence saying what they do; the one that is open is marked.
- In smart mode add/update/delete are disabled and the reason is written in the button's
  hint.
- In the smart table the columns are: category name, subcategories, products, status,
  operations. On a leaf category a **marketplace matching** column enters in between, and
  a marketplace with no match is marked in a separate color.
- The search box goes to the source; if there is no result, text is shown rather than an
  empty table. Results are listed with their full path.
- When the tree changes a yellow strip appears at the top of the page: which marketplace,
  what changed, which category and **how many products were affected**. On a name change
  the old and new names are written together. The `Read it, close` strip closes it and
  reports to the server the sequence that was seen.
- On the Single Add Product form the category field changes according to the active
  source: in system mode a dropdown box, in smart mode a button that opens a selection
  window. A parent category cannot be selected and the reason is written in the window.
- The product record carries two category fields. When the mode changes the category of
  the closed mode is not deleted; when returning, it stands in place.
- The marketplace tree, the inter-marketplace matching and the ledger of changes in the
  tree stand as three tables **in Catalog's `catalog` schema**. The application layer
  reads them through three repository ports.
- The matching data is not computed, it is loaded from a CSV file. The file path is
  `category.mapping_file` in `config.yaml`; if left empty the loading is skipped and the
  matching column stays empty.

## Context and code

| | |
|---|---|
| Context | `Catalog` |
| Aggregate | `Product` (two category links), `ProductCategory` |
| Schema and tables | `catalog.marketplace_categories`, `catalog.category_mappings`, `catalog.category_changes`, `catalog.category_settings`, `catalog.products` (two new columns) |
| Mechanism | outbound port + two adapters · scheduler (one tree sync per day) · circuit breaker and rate limit · change ledger (append-only) · migration |

## Measured

- Screen tests: 59 tests, all passing (16 new for the category source).
- `go test ./...`: all passing; including the four end-to-end scenarios running on real
  PostgreSQL (tree navigation and matching, preservation of the two categories on mode
  change, a deleted category appearing in the strip with the affected product count,
  refusal of the record while the source is closed).
- The real Trendyol tree was pulled: **3866 categories**, 16 roots, 3360 leaves. Because
  it was the first pull, no record was written to the ledger.

## Applied decisions

- [ADR-0044](../../../02-architecture/adr/en/0044-kategori-kaynagi.md) category source
- [ADR-0045](../../../02-architecture/adr/en/0045-kategori-kaynagi-katalogun-icinde.md) the tree standing inside Catalog
- [ADR-0016](../../../02-architecture/adr/en/0016-veritabani.md) a separate schema per module
- [ADR-0043](../../../02-architecture/adr/en/0043-urun-kaydi.md) product record (the category item was moved to ADR-0044)
- [ADR-0040](../../../02-architecture/adr/en/0040-use-case-yerlesimi.md) use case placement
- [ADR-0036](../../../02-architecture/adr/en/0036-guvenlik-tabani.md) record ownership
- [ADR-0023](../../../02-architecture/adr/en/0023-senkronizasyon.md) synchronization
- [ADR-0021](../../../02-architecture/adr/en/0021-dayaniklilik.md) resilience

---

## 2026-12-13 · The category tree was taken inside Catalog

**OpenSpec change:** `17-urun-kategorisi` (14th task group)

**What was requested:** A separate module called `modules/category/` had been opened for
the category tree and this had been done without asking. The developer questioned the
justification for the separation; it was seen that there was no justification and it was
requested that the tree be taken inside Catalog.

**What was done:**

- `modules/category/` was closed. The domain types, repositories, the Trendyol puller,
  the CSV reader and the two commands entered Catalog's tree.
- Three tables were moved from the `category` schema to the `catalog` schema. The
  existing data was copied — the tree was not re-pulled, the ledger was not rebuilt.
- The single `CategorySource` port was removed; in its place came three repository
  ports. Level building and path-strip climbing stayed in the application layer.
- The `/category-service` endpoints that no one called were closed. The `/catalog/...`
  endpoints the screen uses did not change; not a single line changed on the desktop.

**What did not change:** Nothing the user sees. The two sources, the source settings
window, the level-by-level navigation, the matching column, the change strip and the
product form are the same.

**Context and code:** `Catalog` · `catalog.marketplace_categories` ·
`catalog.category_mappings` · `catalog.category_changes`

**Decisions:**
[ADR-0045](../../../02-architecture/adr/en/0045-kategori-kaynagi-katalogun-icinde.md)
the tree standing inside Catalog ·
[ADR-0016](../../../02-architecture/adr/en/0016-veritabani.md) a separate schema per
module · [ADR-0006](../../../02-architecture/adr/en/0006-port-yerlesimi.md) port
placement

---

## 2026-12-13 · Conditional category matching

**OpenSpec change:** `18-kosullu-kategori-eslesmesi`

**What was requested:** The entire leaf category matching built in the previous system
should be transferred, no data should be left out. There were "extreme cases" there and
they had been solved by hand; those should come too.

**What was done:**

- The transferred data was examined: all 3361 Trendyol leaf categories matched. But in
  144 categories the target marketplace's counterpart changes according to the value of
  an attribute — in the source "Hat" is a single category, in the target "Men's Hat" and
  "Women's Hat" are separate leaf categories. Fifteen attributes are in play; the largest
  is Gender.
- The uniqueness key of the matching table was widened to also cover the attribute and
  value identity. A category can now have more than one row on one marketplace.
- Each row carries a resolution state. In a category with a conditional rule the
  unconditional row counts only as the **default**; in its previous state the system
  showed that row as a definite answer and listings being opened in the wrong category
  happened silently.
- A table holding a free-text warning per leaf category was opened. The texts cannot be
  computed; they are information written by the person who built the matching.
- The matching column on the Categories screen draws the four states separately; the
  product form writes the missing attribute.
- The data was loaded: 7633 matches (913 of them conditional), 8 warnings, **all 3360
  leaf categories covered.** State distribution: definite 7377, no counterpart 242,
  manual selection 14.

**Context and code:**

| | |
|---|---|
| Context | `Katalog` |
| Aggregate | `CategoryMapping`, `CategoryMappingNote` |
| Schema and tables | `catalog.category_mappings`, `catalog.category_mapping_notes` |
| Mechanism | migration · data loading from a file · writing in a single transaction |

**Decisions:**
[ADR-0046](../../../02-architecture/adr/en/0046-kosullu-kategori-eslesmesi.md)
conditional matching ·
[ADR-0044](../../../02-architecture/adr/en/0044-kategori-kaynagi.md) §7 matching being
loaded data ·
[ADR-0045](../../../02-architecture/adr/en/0045-kategori-kaynagi-katalogun-icinde.md)
the tree being inside Catalog

---

## 2026-12-13 · The category tree of the four marketplaces

**OpenSpec change:** `18-kosullu-kategori-eslesmesi`

**What was requested:** The categories of the marketplaces that are the target of the
matching should be pulled too. When a category is deleted from a target marketplace this
should be visible. On the Categories screen, next to the category settings, there should
be a notification window; which marketplace changed what should be tracked there.

**What was done:**

- The category tree of all four marketplaces is pulled: Trendyol, Hepsiburada, n11,
  Pazarama. Trendyol continues to be the selection tree; the other three are pulled to
  verify the target of the matching.
- Pulls that require a credential are done with the credential of any connected account.
  The category tree does not change by seller; the connection only opens the door.
- The tree of a marketplace with no connection is not pulled and this is written on this
  screen as **"no connection"**, separate from a pull error.
- A matching whose target is not found in the target tree appears **broken**; the match
  is not deleted. If the target comes back the match corrects itself on its own.
- Broken detection is done only for a marketplace whose tree was actually pulled. When
  the tree was empty every target came out "not found" and all of that marketplace's
  matches appeared deleted; whereas what should be said there is not "deleted" but
  "unknown".
- The pull is done **only at night** (02:00–06:00). The tree is data used during the day;
  because the pull rewrites it from scratch, a run during the day changed the list the
  user was browsing from under them.
- **All four every night.** n11 was at one point pulled once a week; the justification was
  the assumption that its tree was derived by browsing category by category (one run 668
  calls). The assumption was wrong: n11 shut down that SOAP service on 25 January 2025 and
  the supported REST endpoint `GET /cdn/categories` gives the whole tree in a single
  request. The justification fell, so the decision fell too.
- Each marketplace's last pull time, result and error reason are stored. A failed attempt
  does not erase the last successful pull's time.
- A **Marketplace Category Notification** window was added to the Categories screen: on
  the left the four marketplaces, on the right that marketplace's changes, at the top a
  summary of the last pull. The count of unread changes appears on the button.
- The category counter was moved from the title row to the path strip:
  `All Categories (16 categories)`.

**Live verification:** Trendyol 3866 categories (3360 leaves), Hepsiburada 5575
categories (4783 leaves), n11 4351 categories (3686 leaves, 78 roots). The two categories
Hepsiburada removed were caught as broken: `Baby Toothbrush` and `Baby Toothpaste`. All
3679 of n11's targeted matches were found in the pulled tree, meaning there are no broken
n11 matches. Because Pazarama had no connection its tree was not pulled and the screen
writes this separately.

**Context and code:**

| | |
|---|---|
| Context | `Katalog` · `Sales Platform Accounts` |
| Aggregate | `SourceCategory`, `CategoryMapping`, `CategorySyncRun` |
| Schema and tables | `catalog.marketplace_categories`, `catalog.category_mappings`, `catalog.category_changes`, `catalog.category_sync_runs` |
| Mechanism | migration · scheduler · pull calendar · marketplace clients (REST, OAuth) · identity bridge |

**Decisions:**
[ADR-0047](../../../02-architecture/adr/en/0047-butun-pazaryeri-agaclari.md)
all marketplace trees ·
[ADR-0046](../../../02-architecture/adr/en/0046-kosullu-kategori-eslesmesi.md)
conditional matching ·
[ADR-0023](../../../02-architecture/adr/en/0023-senkronizasyon.md) synchronization ·
[ADR-0036](../../../02-architecture/adr/en/0036-guvenlik-tabani.md) record ownership
