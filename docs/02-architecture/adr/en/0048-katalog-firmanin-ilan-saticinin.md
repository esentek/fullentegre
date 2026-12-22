# ADR-0048 — The catalog belongs to the company, the listing to the seller

- **Status:** Accepted
- **Date:** 2026-12-13
- **Decision maker:** Software developer
- **Decision type:** architectural
- **Changed clauses:** [ADR-0036](0036-guvenlik-tabani.md) §10 **record
  ownership** remains in force and does not fall. The only thing that
  changes is what the phrase "seller identifier" in that clause means for
  catalog records: there the filter is the **company** identifier. For
  listings, orders and platform accounts the filter remains the seller
  identifier. The 27 rules other than §10 remain in force as they are.
- **Related:** [ADR-0036](0036-guvenlik-tabani.md), [ADR-0009](0009-aggregate.md), [ADR-0016](0016-veritabani.md), [ADR-0041](0041-katalog-kalem-modeli.md)

## Context

### "Seller" resembles two separate things in this system

In the glossary **seller** (`Seller`) is defined like this: *the business
partner role that lists the company's product in its own channel account.* That
is, the seller is not the company itself; it is the party that sells the
company's goods in its own store.

In the application it appears in two forms, and both work the same way:

- the company's own multiple channel accounts (same company, two Trendyol
  stores)
- the business partner selling the company's product

Neither changes the product's **ownership.** The goods belong to the company;
the seller puts them in its own storefront.

### ADR-0036 §10 says "seller identifier"

[ADR-0036](0036-guvenlik-tabani.md) §10 says this:

> RECORD OWNERSHIP: a seller identifier filter in every query.
> Not "fetch id=5" but "fetch this seller's id=5".

The rationale is correct and strong: in a multi-seller system seller A can
change the identifier in the URL and see seller B's record. This rule closes
that hole and the rule itself is not disputed.

### But the catalog is not partitioned by seller anyway

The database was measured. All fourteen tables in the catalog schema have a
`seller_id`: `items`, `products`, `product_items`, `component_lines`,
`stock_movements`, `units`, `brands` and the others.

All of them carry a **single value**: the **owner** record (role `owner`) in
`partners.business_partners`. That is, the column today effectively means
"company".

This is expected. Every installation belongs to a single company and the goods
in the shop belong to that company. The question "which seller does an item
belong to" has no answer; the item is goods that have entered the shop.

### Adding a product made this confusion visible

The add-product screen was designed to send the same product to the channel
accounts of several sellers. If the product belonged to a seller, three separate
records of the same product would be opened for three sellers: the title would
be changed three times, stock counted in three places, images uploaded three
times.

A new need also appeared: **the owner of a product may not always be the
company.** A business partner can hand over goods saying "list this product".
That product is not physically present in the shop but is entered into the
system and sent to the channels.

This is the answer to a different question from `seller_id`: `seller_id` says
the installation's company, the owner says whose the goods are.

## Decision

### 1 · In catalog records the filter is the company identifier

For products, variants, items, categories, brands, units, stock movements and
production records, the query works with the **company** identifier.

The rule does not change mechanically: the query still never works with `id`
alone, it is still enforced at the repository level, and a query function that
does not take an identifier is still not written. The only thing that changes is
**what** that identifier is.

### 2 · In listings, orders and platform accounts the filter is the seller identifier

A listing is a seller's storefront in a channel. An order comes from that
storefront. The platform account belongs to that seller.

In these records [ADR-0036](0036-guvenlik-tabani.md) §10 remains in force as it
is: seller A cannot see seller B's listing or order.

### 3 · The column name does not change

The `seller_id` column in the catalog tables stays as it is.

The name is wrong but the behavior is right. Reworking fourteen tables, all the
repositories, all the handlers and all the tests just for naming is a bigger job
than the gain; moreover every line touched is a new chance for error. What the
name means is written in this decision.

If the column needs to be renamed it is done as a separate job, in one go and
with its own tests.

### 4 · The product's owner is a separate field

A product carries an **owner** and this is a field separate from `seller_id`:

| Field | Its question | Its value |
|---|---|---|
| `seller_id` | Which installation's record | Always the company |
| product owner | Whose the goods are | The company or another business partner |

A product whose owner is another business partner may not be physically present
in the warehouse.

### 5 · Item ownership is outside this decision

An item (`Item`) continues to belong to the company. How the warehouse
counterpart of a product whose owner is another company will be handled — whether
an item will be opened, and if so what its stock will be — will be handled in a
separate decision.

Today's rule does not change: a product is bound only to its own company's item.

## Why not the others

### Removing `seller_id` from the catalog entirely

The column carries a single value, that is, it carries no information; removing
it is theoretically correct.

But when removed the record ownership rule would be left without a mechanism for
the catalog. Today queries must take an identifier parameter; if the column is
removed that obligation is removed too and writing "fetch id=5" becomes free. The
rule itself was not disputed, only what the identifier is.

Second reason: if in future an installation needs to carry more than one company,
the column is needed again. Removing and re-adding is more expensive than leaving
it in place.

### Renaming the column to `owner_id`

That would be the correct name. But it means fourteen tables, their
repositories, SQL queries, domain types, handler signatures and tests. The real
job of this change is the add-product screen; if the naming cleanup is squeezed
into it, both are left half done.

Besides, the new name would not be exactly right either: the product's **owner**
comes as a separate concept, and `owner_id` would confuse the two.

### Keeping the product owner in a separate table

The owner is a single value per product; a separate table would mean a
one-to-one relation. One more join on every read, no gain at all.

### Making a product whose owner is another company a separate record type

[ADR-0041](0041-katalog-kalem-modeli.md) solved the same question for the item:
everything that enters the shop is a single record type, the kind is a field. The
same rationale holds here too — what changes with the owner is not the product
itself but one of its fields.

## Outcome

- It became written that the filter in the catalog is the company identifier; the
  code does not change.
- An owner field is coming to the product.
- [ADR-0036](0036-guvenlik-tabani.md)'s 28 rules are in force; §10's reading in
  the catalog is in this decision.
