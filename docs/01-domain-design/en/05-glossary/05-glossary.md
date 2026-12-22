# 05 · Shared language glossary

> Last updated: 6 December 2026

The previous document, the [context map](../04-context-map/04-context-map.md), drew what passes
between the boundaries. What passes is not data but words: `Order` hands a package to `Shipping`,
`Catalog` hands a product to `Listing`. This document writes the single definition of those words.

The question asked is this: **what does a word mean inside a given boundary, and what does it turn
into as it crosses the boundary.**

---

## 1 · Why the glossary exists

A shared language means the same word tells everyone the same thing inside a boundary — when
speaking, when writing and in the code. The reason the definition is written down is not to prevent
disagreement; it is to make visible **where** the disagreement is.

For us this work is mandatory, because four marketplaces, a website and dozens of suppliers give
the same thing separate names. If we do not translate, everyone's word begins to live inside the
model at once — every place where the context map puts an `ACL` exists precisely to prevent this.

---

## 2 · How to read the glossary

Each entry states three things: its **definition**, **which context it is valid in**, and its
**name in the code**. The code names are English; the spoken language stays Turkish, because the
business is conducted in Turkish and changing the word breaks the shared language.

There is one rule: **if a word means two separate things in two contexts, it is two separate
entries.** No common parent definition is sought, because such a definition would describe both
sides wrongly.

---

## 3 · Same word, separate meanings

Seven words describe more than one thing. These are the glossary's real work.

### product

Three separate things. Three separate records, with no single common definition among them.

| Context | What it means | In code |
|---|---|---|
| `Catalog` — item | The thing itself that enters the shop: name, stock code, unit, attribute, component line, quantity on hand | `Item` |
| `Catalog` — product | The record of what WE SELL: sales title, description, sale price, category. Bound to one or more items with a quantity | `Product` |
| `Listing` | That product's form on a single channel: price, quantity, channel identifier, publication status | `Listing` |

Crossing the boundary: two `Product`s can be bound to one `Item` record — the same good is sold
under two separate names. If one `Product` goes to four channels, four `Listing`s are born. This is
why the question "is this product for sale?" cannot be answered without naming the channel.

**A product has no stock.** No stock field is held in the product record and no separate ledger is
opened for the product; stock is read from the ledger of the bound items
([ADR-0043](../../../02-architecture/adr/en/0043-urun-kaydi.md)).

The code name `StockItem` fell and was replaced by `Item`
([ADR-0041](../../../02-architecture/adr/en/0041-katalog-kalem-modeli.md)). `Product` had also
fallen in that ADR; it came back once the product became a separate record
([ADR-0043](../../../02-architecture/adr/en/0043-urun-kaydi.md)). An item with no product record is
also a thing that sits in the shop: a sample, a cutting blade, a reel.

### item group · item type · product category

All three look like "grouping" and mixing them up corrupts the data.

| Term | In code | What it groups | Does it carry stock |
|---|---|---|---|
| item group | `ItemGroup` | The items in the warehouse. Three brands of reams under "A4 Paper" | **Yes** — the sum of those under it in the item group's unit |
| item type | `ItemType` | Nothing. It says where the item's cost will land; four values | No |
| product category | `ProductCategory` | The products we sell. "Cleaning › Trash Bag" | No |

The same reel sits in the `35cm Bag Reel` item group, its type is `production component`, and as a
product it is sold in the `Cleaning › Trash Bag` category. The three are independent of one another.

The product category can come from two sources ([ADR-0044](../../../02-architecture/adr/en/0044-kategori-kaynagi.md)):
when the **smart source** is on, the tree is the marketplace's own tree and is not mapped;
when the **system source** is on, the installation builds the tree itself. The item group is in no
case mapped to the marketplace.

### item

Two separate things in two contexts. Not convertible into each other.

| Context | What it means | In code |
|---|---|---|
| `Catalog` | Everything that enters the shop; a single record type | `Item` |
| `Order` | A single line in the order: which listing, how many | `OrderLine` |

The two do not look at the same thing: the item in Catalog is a thing sitting in the shop, the item
in the order is the line of a commitment. When speaking, if it is not said which one is meant,
`order line` is written.

### resale

Two separate things, and mixing them up corrupts the data.

| Term | What it means | Where it is read |
|---|---|---|
| `resale good` (`ResaleGood`) | An item **type**: a good bought ready-made and sold directly. Its cost lands in the cost of goods sold | the item's `item_type` field |
| item with no bill of materials | The item is **not manufactured**, it arrived ready-made | the absence of a component line |

The two are independent. An item of the resale-good type can have a bill of materials — sticking a
label on incoming goods is a component line. An item of the production-component type may have no
bill of materials at all — an externally bought reel has no bill of materials but goes into the
product.

The type says where the cost lands; the presence of a bill of materials says whether the item is
manufactured ([ADR-0042](../../../02-architecture/adr/en/0042-al-sat-kalem-turu.md)).

### listing and ad

`Listing` is the name of the action and the context; `ad` is the record that action produces.

| Term | What it means | In code |
|---|---|---|
| listing | The work of putting a product up for sale on a channel | `Listing` (context) |
| ad | The record that work produces: product + channel + price + quantity | `Listing` (aggregate) |

The word `ad` does not appear in any of the flow files; the business did not give this record a
separate name, because no such record is kept today — the information is entered straight into the
panel. The word was coined at this step.

### dropshipping

Used for two opposite roles, and never written without saying which one.

| Role | What it means | In code |
|---|---|---|
| receiving side | The company sourcing stockless goods from a supplier | `DropshipSourcing` |
| providing side | The company providing stockless goods to a seller | `DropshipFulfillment` |

The two are in separate contexts: the receiving side in `Dropshipping`, the providing side in
`Order`.

### package and shipment

Two stages of the same box. Two separate records in two separate contexts.

| Term | Context | What it means | In code |
|---|---|---|---|
| package | `Order` | Which of an order's items go into the same box | `Package` |
| shipment | `Shipping` | That package's form once handed to the carrier: label, tracking number, carrier | `Shipment` |

Crossing the boundary: `Order` hands over the package, `Shipping` produces a shipment from it. One
order can be split into several packages, each package producing its own shipment.

---

## 4 · Terms

By context. The definitions come from the flow files; the code names were coined at this step.

### Catalog

Since `Stock` and `Manufacturing` are not separate contexts, their terms are here too
([ADR-0041](../../../02-architecture/adr/en/0041-katalog-kalem-modeli.md)).

| Term | In code | Definition |
|---|---|---|
| item | `Item` | Everything that enters the shop: a good for sale, a material entering production, a consumable, a machine part. A single record type; there is no "raw material / finished good" distinction |
| item type | `ItemType` | Where the cost lands when the item is consumed. Four values; it does not say what the item is and does not constrain any other field of it |
| production component | `ProductionComponent` | The item type that goes into the product |
| resale good | `ResaleGood` | An item type bought ready-made and sold directly; its cost lands in the cost of goods sold ([ADR-0042](../../../02-architecture/adr/en/0042-al-sat-kalem-turu.md)) |
| fulfillment consumable | `FulfillmentConsumable` | The item type consumed while preparing the order, not part of the product |
| operating supply | `OperatingSupply` | The item type that makes production possible and goes into no product |
| unit of measure | `UnitOfMeasure` | The measure in which stock is kept. One per item, and a unit that can be exactly measured at every outflow |
| stock code | `StockCode` | The item's unique code with us; mandatory |
| attribute | `Attribute` | Information that consumes nothing; a key : value pair, whose value may be empty |
| component line | `ComponentLine` | Which item, how much of it and in which unit an item consumes |
| component note | `ComponentNote` | A free-text note written on a component line; explains why the quantity is what it is |
| bill of materials | `BillOfMaterials` | All of an item's component lines. Recursive; the same component can go into many items |
| movement | `StockMovement` | Every event that changes the quantity on hand: receipt, issue, scrap, count difference. Carries its reason |
| document | `StockDocument` | The common header of several movements: type, date, supplier, delivery note number. A movement is not written alone, it is a line of a document |
| document kind | `StockDocumentKind` | What the document is: goods receipt, issue, scrap, count. Determines the direction of the lines and the required fields |
| reversing movement | `ReversingMovement` | A new movement that closes a wrongly entered movement by moving the same quantity in the opposite direction. The old movement is not overwritten |
| production record | `ProductionRecord` | The event in which the component lines are processed; it stores a copy of that day's bill of materials. It has no screen of its own: it is born inside the document when a goods receipt is made for an item that has a bill of materials |
| variant | `ProductVariant` | The unit sold. Size 38 and 39 of the same product are separate variants: each has its own barcode, code, price and stock. Every product carries at least one variant |
| product owner | `ProductOwner` | Whose the good is: the company or another business partner who gives us the product to list. Distinct from the field that names the installation's company ([ADR-0048](../../../02-architecture/adr/en/0048-katalog-firmanin-ilan-saticinin.md)) |
| group code | `GroupCode` | The code that gathers a product's variants into a single ad card on a channel. The system generates it, generates it once, and it does not change; if it changes, the card splits |
| bought ready | `BoughtReady` | The mark saying that an item with a bill of materials was not manufactured at that receipt but bought ready-made from the supplier. If marked, the components are not deducted |
| subcontracting | `Subcontracting` | An item being processed externally: folding, dyeing, cutting, sewing |
| scrap | `Scrap` | The part lost during processing that cannot turn into any item |
| stock count | `StockCount` | Counting the quantity on hand by hand and comparing it with the record |
| low stock threshold | `LowStockThreshold` | The quantity below which an alert is raised |
| variant | `Variant` | A form of the same item that differs by color, size and the like; it gets its own barcode. Its relationship to the item model was left to the code in ADR-0041 |
| barcode | `Barcode` | The item's unchangeable identifier |
| shelf location | `ShelfLocation` | The name of where the item sits in the warehouse; under the single-warehouse assumption, plain text that does not split the balance |
| purchase url | `PurchaseUrl` | The address of the item's page at the supplier or manufacturer |
| default supplier | `DefaultSupplier` | The supplier the item is usually bought from; comes pre-filled when a document is opened. It is NOT the item's fixed supplier, the real supplier is a field of the movement |
| seller SKU | `SellerSku` | The code sent to the channel; derived from the `stock code`, changeable on some channels |
| category mapping | `CategoryMapping` | The counterpart of one marketplace's leaf category in another marketplace. Loaded as ready data, not computed at runtime |
| leaf category | `LeafCategory` | A category with no other category beneath it. An ad can be opened only with a leaf category; a product binds only to a leaf |
| category source | `CategorySource` | Where the category tree comes from. Two values: the smart category service and the system category. One of them is on at a time |
| category change | `CategoryChange` | An addition, deletion or rename found in the marketplace tree on sync. Written to a ledger, the installation learns of what it has not read |

Eight terms fell from the old `Catalog` and `Stock` lists. Where they went:

| Fallen term | Where it went |
|---|---|
| product `Product` | `item` `Item` |
| stock item `StockItem` | `item` `Item` — two names for the same thing |
| component `Component` | `component line` — not the item itself, but the link between two items |
| semi-finished good `SemiFinishedGood` | an `item` that has its own component lines and goes into another item; not a separate type |
| resale product `ResaleProduct` | an `item` with no component line. **Note:** this is not the same thing as the `resale good` type — one is the absence of a bill of materials, the other a cost class |
| consumable `Consumable` | the `fulfillment consumable` type |
| product packaging `ProductPackaging` | the `production component` type — part of what is sold |
| shipping packaging `ShippingPackaging` | the `fulfillment consumable` type — cannot be bound to a single item |

#### Movement kinds

`MovementKind`. Says why the movement arose; the type also determines its direction.

| Kind | In code | Direction | Where it is born |
|---|---|---|---|
| opening | `Opening` | inflow | If an opening quantity is entered while the item is being created |
| goods receipt | `GoodsReceipt` | inflow | Goods Receipt document |
| issue | `Issue` | outflow | Issue document |
| scrap | `Scrap` | outflow | Scrap document |
| count | `CountAdjustment` | both directions | Count document; written by the amount of the difference |
| production output | `ProductionOutput` | inflow | The bill-of-materials line of a Goods Receipt document — the manufactured item |
| production consumption | `ProductionConsumption` | outflow | The components in the bill of materials of that same line |
| sale | `Sale` | outflow | Order; not entered by hand |
| reversal | `Reversal` | the opposite of what it closes | Reversing movement or reversing document |

#### Scrap and issue reasons

`MovementReason`. A closed list; `other` is at the end with a free-text note beside it.
The reason it is closed is scrap analysis — in free text the same reason gets entered with
five spellings and cannot be grouped. The reason `other` exists is so that a reason not on the
list does not block the record.

| Document kind | Reasons |
|---|---|
| scrap | torn `Torn` · defective `Defective` · machine fault `MachineFault` · expired `Expired` · other `Other` |
| issue | sample `Sample` · internal use `InternalUse` · damaged `Damaged` · other `Other` |

If `other` is selected, the free-text note is mandatory; if a reason from the list is selected, no
note is required.

### Listing

| Term | In code | Definition |
|---|---|---|
| ad | `Listing` | A product's sales record on a single channel |
| channel | `SalesChannel` | Where the sale is made: marketplace, website, shop, wholesale |
| category attribute list | `CategoryAttributes` | The fields the channel wants filled in according to the selected category |
| approval process | `ApprovalProcess` | The stage in which the ad is reviewed by the channel |
| revision | `RevisionRequired` | The non-approval state that requires the ad to be corrected and resubmitted |
| delisting | `Delisting` | Taking the ad off sale; some of it is reversible |
| channel publication | `ChannelPublication` | With what values a variant goes to a channel: barcode, seller code, prices, stock, VAT. Each field is either derived from the common value or written by hand |
| derived value | `DerivedValue` | A field computed from the common value by the channel's rule. Recomputed when the common value changes |
| overridden value | `OverriddenValue` | A field the user wrote separately for that channel. Preserved even if the common value changes |
| transfer template | `TransferTemplate` | The shipping settings a seller uses on a channel: carrier, warehouse addresses, handling time, desi. Defined per seller and channel |
| variant axis | `VariantAxis` | The attribute the channel marks as variant-forming; size, color, number and the like. Varies per channel and per category |

### Order Management

| Term | In code | Definition |
|---|---|---|
| order | `Order` | A commitment that creates an outflow of goods to a customer; irrespective of which door it came through |
| order line | `OrderLine` | A single product and its quantity in the order |
| package | `Package` | The items of an order that go into the same box |
| dispatch deadline | `DispatchDeadline` | The time the channel grants to hand the order to the carrier; exceeding it incurs a penalty |
| micro export | `MicroExport` | An order type going abroad; its label cannot be printed before an invoice is issued |
| fulfillment model | `FulfillmentModel` | The business model the order arrives with: domestic, micro export, marketplace-brokered. Independent of the marketplace; each channel maps its own flag to these three values |
| brokered sale | `BrokeredSale` | A sale where the invoice is issued not to the customer but to the marketplace's own company. On Trendyol the `is4P` flag says this |
| country code | `CountryCode` | The two-letter code of the country the order goes to. INDEPENDENT of the fulfillment model: the country code of a non-micro-export order can also differ |
| return | `Return` | The customer sending back the good they received and the amount being refunded |
| channel | `Channel` | Which door the order came through: marketplace, website, wholesale, retail. A variation inside the Order context; not a separate boundary |
| local status | `LocalStatus` | The order's status in OUR ledger: new, ready to dispatch, in transit, delivered, cancelled, returned. Distinct from the marketplace's own status and lives alongside it |
| cargo code | `CargoCode` | The code the marketplace gives the package. Not the same thing as the `tracking number` produced by the carrier; depending on the marketplace it is created as soon as the order drops or after the package is prepared |

### Shipping

| Term | In code | Definition |
|---|---|---|
| shipment | `Shipment` | A package handed to the carrier |
| tracking number | `TrackingNumber` | The number produced by the carrier for the shipment |
| carrier | `Carrier` | The carrier that physically transports the package |
| shipping provider | `ShippingProvider` | An intermediary that hosts several carriers, gathers prices and produces the label |
| shipping label | `ShippingLabel` | The document stuck to the package that the carrier reads |

### Business Partners

| Term | In code | Definition |
|---|---|---|
| business partner | `BusinessPartner` | Every person or organization with a business relationship; the company itself is also a business partner |
| role | `BusinessPartnerRole` | A business partner's position; a business partner can carry several roles at once |
| owner | `Owner` | The company that made the installation itself; the business partner issuing the invoice, the true owner of the API connections |
| customer | `Customer` | The business partner role that buys goods from the company |
| supplier | `Supplier` | The business partner role that supplies goods to the company |
| seller | `Seller` | The business partner role that lists the company's product in its own channel account; is also a customer |
| channel seller name | `ChannelSellerName` | The single name under which a business partner's stores on the channels are gathered in the system. Needed because the same business partner's store name can differ on each channel (it must be changed if the name is taken); the order panel groups by this name, not by the legal name |
| wholesale customer | `WholesaleCustomer` | The business partner role that sources from the company other than the end customer |
| current account | `CurrentAccount` | The record in which a business partner's debt and credit are kept |

### Sales Platform Accounts

| Term | In code | Definition |
|---|---|---|
| platform account | `PlatformAccount` | A seller's account on a channel |
| access level | `AccessLevel` | What the company can do in that account |

### Dropshipping

| Term | In code | Definition |
|---|---|---|
| XML supplier | `XmlSupplier` | A wholesaler who publishes its product catalog as XML |
| dealership agreement | `DealershipAgreement` | A sales relationship established with the supplier, based on a periodic fee |
| dealer feed url | `DealerFeedUrl` | The XML address the supplier defines for that dealer alone |
| supplier category | `SupplierCategory` | The supplier's own category name; unrelated to the channel category |
| subscription fee | `SubscriptionFee` | The amount paid for access to the supplier |

### Invoicing

| Term | In code | Definition |
|---|---|---|
| invoice | `Invoice` | The order's official document |
| invoicing gateway | `InvoicingGateway` | The external application that issues the invoice and sends it to the channel |

### Identity & Access

| Term | In code | Definition |
|---|---|---|
| user | `User` | The person who logs in to the application |
| permission | `Permission` | What a user can do |

---

## 5 · The words of external systems

This table is the job of every `ACL`. The external system uses its own word, we translate it to
our own word; the outside word does not enter the boundary.

| Outside | With us | Where it is translated |
|---|---|---|
| `listingId`, `productCode`, product code | `ad` identifier | `Listing` |
| taking into processing, packing, approving | **readying the order for dispatch** | `Order` |
| automatic packing | the channel readying the order on its own | `Order` |
| cargo code (produced by the channel) | `tracking number` | `Shipping` |
| connected site | the channel definition in the shipping provider | `Shipping` |
| supplier barcode | `barcode` | `Dropshipping` |
| current card, current record | `current account` | `Invoicing` |

Three names for the same work that change from channel to channel — taking into processing,
packing, approving — come down to a single word. This is the glossary's hardest-working row: because
the same work has three names today, every panel has to be reasoned about separately.

---

## 6 · Words that do not enter the model

Some words appearing in the flow files are the names of today's manual work. Because they are the
very thing being solved, they have no counterpart in the model; they need to enter the glossary as
problems, not as terms.

| Word | What it means today | Why it does not enter the model |
|---|---|---|
| round | Walking through each seller's each panel in turn | Walking through the panels one by one goes away |
| pick grouping | Separating labels by hand on the table | The grouping will be derived from the record, not from paper |
| order label | A document printed to convey order information to the customer | Not used because it gets confused with the shipping label |

---

## Next step

The domain design ends here. There are six documents in hand: what the business is, the event dump,
the subdomains, the bounded contexts, the map between them and this glossary.

Next is the code itself. The glossary's code names pass directly into it: `Item`, `Listing`,
`Order`, `Shipment`, `BusinessPartner`. If a class name is not in this glossary, either the glossary
is incomplete or that class is unnecessary.
