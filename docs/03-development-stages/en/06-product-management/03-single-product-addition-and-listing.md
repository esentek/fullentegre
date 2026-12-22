# Single product addition and listing

- **Date:** 2026-12-13
- **Screen:** Single Add Product · Transfer Templates
- **OpenSpec change:** `19-tekil-urun-ekleme-ve-ilan`

## What was requested

The product being entered into the system once and being able to go out from the same
screen to more than one marketplace and to the web site as a listing. A copy is being
taken from a previously used system, but the places that silently worked wrong there will
be fixed.

The described state of the screen:

- In the general information box: product title, category, brand, tags, product
  description and product images. **Description and image are required too**; without the
  two no product can be opened on any channel.
- There is no field called "product type". Type is a cost class; it is not a field of the
  product itself (ADR-0041). In its place stand the product's items and the item's bill of
  materials.
- Variant means the product itself: barcode, sale price, stock are on the variant.
- Each marketplace has its own section; under the section a **seller** and that seller's
  **transfer template** are selected. The fields are not static, they come from the
  channel's own category.
- However many variants there are, there are that many rows in each channel section.
- The common value passes through the channel rule and is **derived** onto the channel
  row; if the user wrote a field by hand, that field is **preserved** even if the common
  value changes.
- The user uploads the image from their computer; the system converts it to a publicly
  accessible address and gives the channel that address.
- Product owner is a separate field: the goods can belong to the company using the
  application as well as to another company.

## What was done

### Record ownership was split in two

- Catalog (product, item, category, brand) belongs to the **company**; the listing, the
  order and the channel account belong to the **seller** (ADR-0048). The product also
  carries a **product owner** field: whose the goods are, separate from whose the record
  is.
- The `seller_id` column name stayed as it was in fourteen tables; its meaning was written
  in the ADR. The cost of renaming is greater than its gain.

### The variant became the product itself

- `barcode`, `sale_price` and `vat_rate` were removed from the `products` table; the three
  were moved to the `catalog.product_variants` table. A variant was produced for every
  existing product, there was no data loss.
- The product carries a **group code**: a ten-character code that keeps the variants of the
  same product together on the channel. There are no letters or digits that can be confused
  in the alphabet (0, 1, I, O, l).
- The barcode is unique within the product; an empty barcode is allowed, because depending
  on the channel there can be a variant with no barcode.

### The channel row is kept per variant

- `catalog.channel_publications`: one row for each **variant × channel**. The previously
  used system kept the row at the product level and stored only the first variant's value.
- Next to each field there is a separate **written by hand** mark. When the common value
  changes, derived fields are recomputed, flagged fields are not touched.
- Every field that changes because of a channel rule is returned as a **note**: which value
  turned into what, and the reason, is written on screen. No silent clipping.
- The channel rules are in one place, in four adapters (`trendyol`, `hepsiburada`, `n11`,
  `pazarama`). The screen knows no channel rule.

### The transfer template became a separate screen

- `catalog.transfer_templates`: a template per seller × channel; fields like the cargo
  carrier and return address stand in the template. The template name is unique within the
  same seller, free across different sellers.
- When a channel is selected on the product form, that channel's template is selected;
  without a template no dispatch is prepared. Another seller's template cannot be selected.
- When a seller is selected, that seller's warehouse addresses come in and are stored.

### Attributes come from the channel itself

- `catalog.channel_category_attributes` and `channel_attribute_options`: the channel's
  category schema is stored, if older than a week it is re-pulled. If the user wishes they
  can refresh it by hand.
- Required attributes are open at the top of the form; optional ones stand closed. An
  attribute that is a variant axis (like color, size) is asked per variant, the others at
  the product level.
- The brand name is resolved separately for each channel. If it cannot be resolved the
  record does not stop, a **warning** is returned — there is no error to hunt for on the
  channel panel.

### Image: the local copy is the master source

- The user uploads the file from their computer. The format is validated **from the
  content**, the extension is not trusted; the file name is produced by the system.
- The file is written locally and the master source stays there. The publicly accessible
  address given to the channel is single-use: before dispatch it is checked that it is
  alive, if found dead it is re-uploaded from the local copy.
- To the client an **identity** is returned, not the local path; the path is resolved on
  the server. The server's file path does not leak to the client and the client cannot
  write whatever path it wants.
- The hosting chain is ordered by lifetime. The previously used system's order was exactly
  the opposite: the first host tried deleted the file the soonest and the image died while
  the product was waiting for the channel's approval.

## Context and code

| | |
|---|---|
| Context | `Katalog` · `Sales Platform Accounts` |
| Aggregate | `Product` (product owner, group code, variants, images), `ProductVariant`, `ChannelPublication`, `ChannelTarget`, `TransferTemplate`, `ChannelAttributeValue`, `ProductImage` |
| Schema and tables | `catalog.product_variants`, `catalog.channel_publications`, `catalog.product_channel_targets`, `catalog.channel_attribute_values`, `catalog.transfer_templates`, `catalog.channel_warehouse_addresses`, `catalog.channel_category_attributes`, `catalog.channel_attribute_options`, `catalog.product_images`, `catalog.products` (two new columns, three columns removed) |
| Mechanism | four migrations (022–025) · channel rule adapters · brand resolver · image hosting chain · schema refresh (lifetime-aware) · rate limit |

## Measured

- Screen tests: **91 tests, all passing.**
- Field measurement: all the fields on the channel row are visible and of the same width
  on the same channel (barcode 150, seller SKU 140, price 104 pixels); the row height is at
  least its minimum size, meaning nothing is cramped.
- End-to-end (real PostgreSQL): three variants × two channels produce six rows; a
  hand-written value does not bleed onto neighboring rows; when the common value changes the
  derived is refreshed, the hand-written is preserved; when a variant is deleted the channel
  row is dropped; the local copy and the address of an uploaded image are stored together.
- Image chain end-to-end: a file passing through the upload endpoint is written locally, its
  address is produced and validated, when the address dies it is re-uploaded from the local
  copy.

## Two bugs caught along the way

- The upload endpoint was extracting the image's identity with `path.Base`. Because on
  Windows the backslash is not counted as a separator, the **whole path** was returned as
  the identity and the path could not be resolved when the product was saved. Fixed with
  `filepath.Base`.
- When the product was read the image's identity was not returned at all. Because the edit
  screen reads the product and sends the same list back, an uploaded image **lost its source
  on the second save**.

## Applied decisions

- [ADR-0048](../../../02-architecture/adr/en/0048-katalog-firmanin-ilan-saticinin.md) catalog belonging to the company, listing to the seller
- [ADR-0041](../../../02-architecture/adr/en/0041-katalog-kalem-modeli.md) item model (the absence of a product type field)
- [ADR-0036](../../../02-architecture/adr/en/0036-guvenlik-tabani.md) record ownership, the file name being produced on the server
- [ADR-0040](../../../02-architecture/adr/en/0040-use-case-yerlesimi.md) use case placement
- [ADR-0016](../../../02-architecture/adr/en/0016-veritabani.md) a separate schema per module, no foreign key across schemas
- [ADR-0006](../../../02-architecture/adr/en/0006-port-yerlesimi.md) port placement
- [ADR-0046](../../../02-architecture/adr/en/0046-kosullu-kategori-eslesmesi.md) conditional category matching
- [ADR-0021](../../../02-architecture/adr/en/0021-dayaniklilik.md) resilience (validation and backup in the hosting chain)

---

## 2026-12-14 · Screen tour: category panel, marketplace rules, layout

**OpenSpec change:** `19-tekil-urun-ekleme-ve-ilan`

**What was requested:** The screen was reviewed one by one and corrections were requested
relative to the old system the user themselves used. It took three rounds.

**What was done:**

- **Category selection became a dropdown panel.** When the box is clicked the panel opens:
  at the top a search box, below it the source name and the categories. There is an arrow to
  the right of one that has a subcategory; when clicked you descend into it and a back button
  appears at the top. The search is done on the source, when cleared the tree is returned to.
- **The marketplace field rules were moved to the screen but do not live on the screen.** A
  `Describe()` was added to the four channel adapters, a new endpoint
  (`GET /catalog/channel-rules`) gives these, and the ⓘ next to each field is filled from
  this list. When a fifth channel is added not a single line changes on the desktop.
- **The derived value appears before saving.** `POST /catalog/channel-preview` passes the
  common values through the channel rule and returns the result; it writes nothing. The
  moment the user fills the variant and says "Add" the rows are filled with the real value.
  The screen does not know the rule.
- **The channel suffixes also go onto the seller code:** `_ty`, `_hb`, `_n11`, `_pa`.
  Hepsiburada takes no suffix on the barcode (thirteen digits required), it uppercases the
  seller code and gives it a suffix.
- **A marketplace with no dispatch does not open a row.** A `SupportsProductUpload()` was
  added to the `Platform` type; Amazon, İdefix, PttAVM and İdeaSoft stand closed and the
  reason is written. The cargo integration (Kargonomi) is dropped from the list entirely with
  `IsSalesChannel()`.
- **The form state is preserved:** when leaving the page and returning nothing entered is
  deleted; it is cleared only when saved.
- **Layout:** the cards are at 80% of the page, the sections are collapsible, each section
  has its own background, and inside the marketplace box stand the framed "Category and
  Attributes" and "Seller and Transfer Template" boxes. The tag is on its own row above the
  variant.
- **Nunito** font was embedded inside the application (with the OFL license).

**Bugs caught in this round:**

- When the product form was opened from the menu it could not get the company identity and
  did no loading; all the boxes stayed silently empty. The tests checked the inside of the
  form, they did not check the PATH INTO the form. A fake API client was added and the
  opening chain was tested end to end.
- There was a function that drew the sellers and it had a test too but in production no one
  called it.
- The product owner box was pulling the supplier list.
- The identity of the uploaded image was not returned at all on the read path; the edit
  screen lost the image's source on the second save.

**Context and code:**

| | |
|---|---|
| Context | `Katalog` · `Sales Platform Accounts` |
| New endpoint | `GET /catalog/channel-rules` · `POST /catalog/channel-preview` |
| Schema and tables | did not change |
| Mechanism | channel rule adapters · platform capability flags |

**Decisions:**
[ADR-0048](../../../02-architecture/adr/en/0048-katalog-firmanin-ilan-saticinin.md)
catalog belonging to the company ·
[ADR-0040](../../../02-architecture/adr/en/0040-use-case-yerlesimi.md) use case
placement (a query with a body under `query/`) ·
[ADR-0006](../../../02-architecture/adr/en/0006-port-yerlesimi.md) port placement
