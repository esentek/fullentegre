# Product dispatch and listing management

- **Date:** 2026-12-15
- **Screen:** Main Products · Single Add Product · Seller / Marketplace Products
- **OpenSpec change:** `20-urun-gonderimi-ve-ilan-yonetimi`

## What was requested

After a product is saved into the system it should be dispatched to the marketplace.
Because the four marketplaces do not all give the same answer, how the dispatch result is
to be read should be researched one by one. Listings already standing on the marketplace
should not be deleted and reopened; those listings should be found and bound to our product
record. A product's listings should appear separately per seller: two sellers can sell the
same product on the same marketplace and each has a separate stock, price and marketplace
identity.

The same pipeline will later be used when supplier products are loaded too; that is why the
dispatch code should not know the source.

## What was done

- Dispatch became a **job queue**: one job per product × marketplace × target seller. The
  user's request finishes with writing to the queue; a background job does the dispatch.
- **Three separate background loops** were set up: the one that dispatches, the one that
  asks for the result with a tracking key, the one that asks for the listing's status on the
  marketplace. The three are separate, because the tracking key's lifetime is hours but the
  approval process takes days.
- Before dispatch the **listing is queried**. If the listing exists it is bound to, no new
  listing is opened. If it cannot be queried, no dispatch is done at all.
- The four marketplaces' **permission matrix was written as data**: which operation is open
  in which status, the marketplace adapter reports as a table. The buttons on the Main
  Products screen are drawn from that table and there is not a single condition on the screen
  that looks at the marketplace name.
- The marketplace's **status name and error sentence are stored raw**, shown on screen as
  they are. No marketplace gives an error code; the text is the single source.
- The **Seller / Marketplace Products** screen was an annotated waiting page, now it is
  real: unbound listings are listed and bound to a variant with "Bind to Main Product".
- On the Main Products screen the product's **Operations → Marketplace Listings** menu opens
  a section below the table: a seller heading, marketplace rows under it, and the dispatch
  status per target.

## Context and code

| | |
|---|---|
| Context | `Katalog` · `Hesap Bağlantıları` |
| Aggregate | `ProductDispatch`, `ChannelPublication` |
| Schema and tables | `catalog.product_dispatches`, `catalog.channel_publications` |
| Mechanism | job queue (in the database) · row lock (`FOR UPDATE SKIP LOCKED`) · retry with increasing intervals · circuit breaker · rate limit · migration |

## Applied decisions

- [ADR-0053](../../../02-architecture/adr/en/0053-urun-gonderimi.md) product dispatch
- [ADR-0054](../../../02-architecture/adr/en/0054-gonderim-kanala-gore-degisir.md)
  dispatch varies by channel
- [ADR-0048](../../../02-architecture/adr/en/0048-katalog-firmanin-ilan-saticinin.md) catalog the company's, listing the seller's
- [ADR-0036](../../../02-architecture/adr/en/0036-guvenlik-tabani.md) record ownership
- [ADR-0040](../../../02-architecture/adr/en/0040-use-case-yerlesimi.md) use case placement
- [ADR-0038](../../../02-architecture/adr/en/0038-yetkilendirme-modeli.md) authorization model
- [ADR-0023](../../../02-architecture/adr/en/0023-senkronizasyon.md) synchronization
