# 03 · Bounded contexts

> Last updated: 6 December 2026

This document determines FullEntegre's bounded contexts. The boundaries were derived from the nine
flow files under `01-event-storming/` and from the timeline; beneath each distinction is written which
event group, which actor and which number it rests on.

The previous document, the [subdomain classification](../02-subdomain-classification/02-subdomain-classification.md),
said into which areas the business splits and which of them are distinguishing. Here the question asked
changes: **where should the boundary pass.**

---

## 1 · Why the question changes

| | Subdomain | Bounded context |
|---|---|---|
| Which space | problem | solution |
| How it is found | discovered | designed |
| Criterion | a consistent business activity | the consistency of the model and the language |
| Who decides | the business itself | us |

While determining the subdomains, the language finding was only a hint. Here it becomes the criterion
itself: **the place where a word's meaning changes is the place where the boundary between two
contexts passes.**

A context is at the same time a unit of data ownership. Each context owns its own data; it does not
read another context's table and does not take that context's domain objects inside itself. The
transition between them is by translation or by contract.

> [!NOTE]
> A bounded context does not mean a microservice. FullEntegre will start as a single application, with
> the contexts as modules isolated from one another. If the boundary is drawn correctly, separating a
> module later becomes easy; if drawn wrongly, splitting into microservices only makes the mistake more
> expensive.

---

## 2 · Five criteria

A bounded context is the boundary within which a single domain model and that model's language are
valid. Inside the boundary each term means one thing: when `product` is said everyone thinks of the
same thing, `cancellation` describes a single piece of work. Outside the boundary the same word may
well mean something else, and this is not a mistake — the very reason the boundary exists is exactly
this.

On the technical side a context is a unit of ownership. It owns its own data; it does not read another
context's table, does not take that context's objects inside itself. The transition between two
contexts is by translation or by a defined contract. In the code this appears as a module isolated
from the others.

So how does someone with a business flow in front of them — a list of events that have finished
happening — find this boundary? Not by looking at the events one by one. They look for the places where
the character of the work changes. Four things change that character.

**Language.** If the same word begins to mean one thing in one place of the flow and something else in
another, those two places are not sitting in a single model. `product` is the example of this. On the
catalog side the product is the description of what we sell: a single record with a name, description,
image and barcode; it does not enter approval, has no status, we own it. On the marketplace side the
product is that description's form put up for sale on a particular marketplace: it enters approval, can
be rejected, drops to passive and lives separately on each marketplace.

**Responsibility changing hands.** If up to a point we are producing the events and from a point on the
other party begins producing them, the flow is leaving our hands there. We create the product, we enter
its information, we send it to the marketplace; but from that moment on the events of its being
approved, revision being requested and its being deactivated are produced by the marketplace.

**The owner of the data.** Each event is written somewhere, and if who keeps that record and who can
change it changes, the model has changed too. The name and image we entered into the catalog sit in our
record, we change them when we want; the same product's status on the marketplace sits in the
marketplace's record and we cannot write there.

**The owner of the rule.** If in one place we set the rule and in another place someone from outside
sets it, the business logic of those two places cannot live in the same boundary. We decide which image
and description go on a product; the marketplace decides whether that product is put up for sale.

These four look for a boundary. But working with these alone fragments the system needlessly, because
every difference begins to look like a boundary rationale. The fifth criterion sets the balance:
**changing together.** If two parts always change at the same time, the boundary placed between them
takes away more than it gives — they are a single context. When a product's bill of materials changes,
the stock of its components and how many of that product can be prepared change at the same time.

| Criterion | Its question | Direction |
|---|---|---|
| **Language and meaning difference** | Does the same word mean two separate things in two places | splits |
| **Responsibility changing hands** | Who produces the events, where does it change hands | splits |
| **Data ownership** | Who keeps the record, who can change it | splits |
| **Business rule difference** | Who sets the rule, is the same rule valid everywhere | splits |
| **Changing together** | Do two parts always change at the same time | merges |

We have the material to apply these criteria ready: the events extracted from the business flows, those
events arranged onto a single timeline, and the subdomains the business is split into.

While the events in the business flows were arranged onto a single timeline, they split into groups on
their own: the product coming into being, the order being born, the package being prepared, the
shipment going out, and so on. **But these groups are not bounded contexts.** A group only shows which
phase the work is in; a context shows where the model and the language stay consistent. The groups are
not the boundary itself but the material against which the boundary is tested.

On the timeline there are **305 events** and all of them sit under these 23 groups:

| # | Group | Events |
|---|---|---|
| | **Product line** | **100** |
| 1 | The product comes into being | 33 |
| 2 | In dropshipping the product does not come into being, notice of it arrives | 7 |
| 3 | The product is listed on the sales channels | 29 |
| 4 | The product lives on the marketplace | 31 |
| | **Order line** | **178** |
| 5 | The order is born | 12 |
| 6 | The order is seen — marketplace | 11 |
| 7 | The preparation decision and the package taking shape — marketplace | 12 |
| 8 | Physical preparation | 7 |
| 9 | An attempt to recognize the customer | 10 |
| 10 | Breaking down a prepared package | 8 |
| 11 | The website order is seen | 5 |
| 12 | The website shipment is prepared — through the shipping provider | 19 |
| 13 | The shipment goes out | 14 |
| 14 | In dropshipping the preparation is external | 9 |
| 15 | The order of sellers whose panel we cannot access | 6 |
| 16 | The wholesale order | 20 |
| 17 | The retail sale | 7 |
| 18 | Invoice | 4 |
| 19 | Deviations — cancellation, return, loss, penalty | 33 |
| 20 | The common close of the order line | 1 |
| | **Intersections** | **27** |
| 21 | Stock | 11 |
| 22 | Business partners | 9 |
| 23 | Outside the line: consumables and gift | 7 |

---

## 3 · Applying the criteria

We have 305 events, the 23 groups they split across, and the branches the groups split into within
themselves. So how will the five criteria be applied to these events?

We do not pass the events through one by one. When the timeline was built the events were already split
into phases, and the phases branched within themselves. These two levels give us two combs: we ask the
criteria first of the group headings and draw the coarse distinction from there. If the exact place of
the boundary is not visible at the group level, we go down a level, to the branches. For most
boundaries the group suffices.

Three examples.

### 3.1 · How Catalog and Listing were separated

When we look at the 23 group headings, the word `product` occurs in four groups at once. One describes
dropshipping and the product there never comes into being at the company, so we left it to the
`Dropshipping` side. The remaining three are these:

`The product comes into being` (33 events) — the product physically emerges. By one of three ways: it
is bought ready-made and sold, assembled from components, or manufactured from a semi-finished good. In
the end it enters the shelf and is stocked.

`The product is listed on the sales channels` (29 events) — the product's name, description, image,
barcode, category and attributes are entered into the panels, then it is sent to the marketplace.

`The product lives on the marketplace` (31 events) — the product is now in the marketplace's hands: it
is approved, revision is requested, it is closed for sale, drops to passive, is archived.

The first is physical existence: the thing itself that enters the shop. The remaining two are the
product existing and living on the channels — two phases of a single thing, not separate contexts.
Against these two stands the channel-independent description of the product; the description and the
physical existence sit in the same boundary ([3.3](#33--how-manufacturing-and-stock-entered-catalog)).

> [!NOTE]
> In my first attempt I separated the `The product is listed on the sales channels` and `The product
> lives on the marketplace` groups from each other and extracted two contexts, `Catalog` and `Ad`. The
> domain expert corrected it: both are the channel side, no boundary passes between them. The real
> distinction is here — for a marketplace the channel is single, itself; so in their model the product
> and the ad do not have to be separated. We are the integrator, with us the same product lives on four
> marketplaces, the site, the shop and wholesale at once. The question "is this product for sale?"
> cannot be answered without naming the channel. The distinction is not a preference for us but a
> necessity.

| Criterion | Answer |
|---|---|
| Language | `product` on one side a channel-independent description, on the other a channel record with a status |
| Responsibility | we write the description; after it is sent to the marketplace, 16 events are produced by the marketplace |
| The owner of the data | the description is in our record, the status in the channel's record — we cannot write there |
| Business rule | we determine the content; the approval regime differs on each marketplace, on one it does not appear at all |
| Changing together | none — updating the description does not update the ad on its own, resending is required |

Result: two separate contexts — **Catalog** and **Listing**.

### 3.2 · Why Order was not split

Here the opposite happened. On the order line there are sixteen groups and at first glance each channel
seems to want its own context: marketplace order, site order, wholesale, retail, dropshipping. When we
asked the criteria, it did not turn out that way.

| Criterion | Answer |
|---|---|
| Language | `order` is the same thing in all four channels: the commitment the customer gave |
| Responsibility | the same pattern in every channel — the outside produces the order, we see it |
| The owner of the data | the order record is in the channel, the preparation record with us; this too is the same in every channel |
| Business rule | the dispatch deadline and penalty change by marketplace, but this is a channel variation, not a separate model |
| Changing together | the preparation decision, physical preparation and breaking down the package always move together |

No criterion requires splitting, the fifth requires merging. Result: a single context — **Order**. The
channel difference is not a boundary but a variation within the same boundary.


### 3.3 · How Manufacturing and Stock entered Catalog

On the subdomain list `Manufacturing` and `Stock` were separate areas. On the context side neither
stayed separate; the merge happened in two steps.

**First step: Manufacturing entered Stock.**

The relevant groups are `The product comes into being` (33 events) and `Stock` (11 events). In the
first the product emerges by one of three ways: it is bought ready-made, assembled from components, or
manufactured from a semi-finished good. In the second there is the shelf itself: count, inflow, outflow,
scrap, low stock.

Here the fifth criterion comes into play, because **each manufacturing step is at the same time a stock
movement.** A component is bought — stock inflow. A component goes into the product — stock outflow. A
semi-finished good goes to subcontracting — stock outflow. Scrap occurs in subcontracting — stock loss.
The processed product returns — stock inflow. Of the 33 events in the `The product comes into being`
group, 15 directly describe these movements, and the events' own names also say this: `The components'
stock inflow was written nowhere`, `The semi-finished good's stock outflow was written nowhere`, `The
product's stock inflow was written nowhere`.

So if `Manufacturing` were a separate context, it would have to write to `Stock` at every step. Two
parts constantly exchanging data shows that the boundary placed between them takes away more than it
gives.

| Criterion | Answer |
|---|---|
| Language | `stock` is the same thing in all three branches and in the `Stock` group: how many of that thing there are |
| Responsibility | almost all of the 44 events are ours; it goes outside only in subcontracting and goods purchasing |
| The owner of the data | shelf, quantity, bill of materials, scrap — all in our record |
| Business rule | deriving the quantity from the bill of materials and deducting scrap are both our rule |
| Changing together | **yes** — every manufacturing step is a stock movement; 15 of the 33 events describe this |

**Second step: Stock entered Catalog.**

What remained was the boundary between `Catalog` and `Stock`, and that boundary fell here: the whole
description of a thing — its name, code, unit, bill of materials — is in `Catalog`, but how many of that
thing there are is in `Stock`. A single record ends up with two owners.

| Criterion | Answer |
|---|---|
| Language | the same — the thing counted is the very thing described |
| Responsibility | both are ours; it goes outside only in goods purchasing and subcontracting |
| The owner of the data | both are in our record |
| Business rule | in both we set the rule |
| Changing together | **yes** — when an item is created its stock is born, when the bill of materials changes its consumption changes |

Again four criteria do not require splitting, the fifth requires merging. Result: a single context —
**Catalog**. Everything that enters the shop is there as a single-type **item** record; the "raw
material or finished good" distinction is not in the model, because the distinction varies by sector and
turns over time. A thing being for sale arises not from its item but from an ad being opened on a
channel — the ad is the work of `Listing`.

The whole model is in
[ADR-0041](../../../02-architecture/adr/en/0041-katalog-kalem-modeli.md): item, type, unit, attribute,
component line, movement.

`Manufacturing` and `Stock` really are separate areas in the problem space — the company assembles
components, gives work to subcontracting, has scrap. But in the solution space they live inside the same
model. The threshold at which `Manufacturing` will want its own boundary in the future is also written
in the same ADR: **the day an intermediate state the software has to remember comes into being.**
Subcontracting is today a process in the world, a moment in the record; the day the question "how many
reels are at the workshop right now?" has to be answered, that moment turns into a state.

### The rest

We asked the same question of all 23 groups. For most the answer came out short, because the transfer of
ownership was either obvious or nonexistent: the supplier's XML entirely the supplier's, the invoice
entirely the invoicing integration's, the shipping side entirely the shipping provider's. In the end
nine boundaries remained.

---

## 4 · The determined bounded contexts

| # | Context | English | The owner of its data |
|---|---|---|---|
| 1 | Account connections | `Sales Platform Accounts` | us |
| 2 | Catalog | `Catalog` | us |
| 3 | Listing | `Listing` | the marketplace; on the site, us |
| 4 | Order | `Order Management` | us; the order is produced by the channel |
| 5 | Shipping | `Shipping` | the shipping provider and the carrier |
| 6 | Dropship sourcing | `Dropshipping` | the supplier |
| 7 | Business partners | `Business Partners` | us and the invoicing integration; the company itself is also a business partner (`Owner` role) |
| 8 | Invoicing | `Invoicing` | the invoicing integration |
| 9 | Identity | `Identity & Access` | us |

`Catalog` carries three subdomains at once: `Catalog Management`, `Stock` and `Manufacturing`
([ADR-0041](../../../02-architecture/adr/en/0041-katalog-kalem-modeli.md)).

---

## 5 · Comparison with the subdomains

```mermaid
flowchart LR
  subgraph sd["subdomain"]
    S1["Marketplace and site connections"]
    S2["Order management"]
    S3["Catalog management"]
    S4["Stock"]
    S5["Manufacturing"]
    S6["Dropship sourcing"]
    S7["Business partners"]
    S8["Shipping"]
    S9["Invoicing"]
    S10["Identity and access"]
  end
  subgraph bc["bounded context"]
    C1(("Account<br/>connections"))
    C2(("Order"))
    C3(("Catalog"))
    C4(("Listing"))
    C5(("Dropship<br/>sourcing"))
    C6(("Business partners"))
    C7(("Shipping"))
    C8(("Invoicing"))
    C9(("Identity"))
  end
  S1 --> C1
  S2 --> C2
  S3 --> C3
  S3 --> C4
  S4 --> C3
  S5 --> C3
  S6 --> C5
  S7 --> C6
  S8 --> C7
  S9 --> C8
  S10 --> C9
```

Seven subdomains sat one-to-one on their context. `Catalog management` was split in two; one of the
split parts merged into the same context as `Stock` and `Manufacturing`.

| Deviation | Direction | Rationale |
|---|---|---|
| Catalog management → Catalog + Listing | split | All five of the five criteria pointed to the same place |
| Catalog management + Stock + Manufacturing → Catalog | merge | The changing-together criterion in two steps: every manufacturing step is a stock movement, and stock is the item's own information |

In classic accounts each subdomain is seen mapped to a bounded context; we too started at the table that
way. But when we asked the criteria of our own events, this mapping broke in two places: `Catalog
management` was split in two because it diverged too much to stand in a single model; `Manufacturing`
and `Stock` stayed inside `Catalog` because they are too bound to the item itself to carry a boundary of
their own.

An area being separate in the problem space does not mean it requires a separate boundary in the
solution space. The rationale is in [3.3](#33--how-manufacturing-and-stock-entered-catalog), the whole
model in [ADR-0041](../../../02-architecture/adr/en/0041-katalog-kalem-modeli.md).

## 6 · The three deferred discussions

The [`02-subdomain-classification/`](../02-subdomain-classification/02-subdomain-classification.md)
step had deliberately left three discussions to this step. Two closed above, one stayed open.

| Discussion | Status | Where |
|---|---|---|
| Does the catalog split between the marketplace and the site | Closed — it split, but not on that axis | 3.1 |
| Does `Order management` split because it carries three jobs | Closed — it did not split | 3.2 |
| The return's money paths that diverge per channel | **Open** | — |

### Left open: the return money

The refunded money returns by three separate paths and in each path a different actor pays.

| Channel | Who refunds the money | What we see |
|---|---|---|
| Marketplace | the marketplace | only the return record on the panel |
| Site | us, through the bank's virtual POS | the whole transaction |
| Dropshipping | us; the supplier covers the amount, covers it partly, or does not cover it at all | the whole transaction and the bargaining with the supplier |

Here two criteria may point to a separate boundary: the responsibility for the money movement changes by
channel and so does the owner of the record. But there is not enough material to decide — the return
side is the shallowest place in the dump; there are a total of twenty events in the return sections of
the three flows and the frequency of all of them is `rarely`.

For now the return events sit inside `Order`. Once the return flow is dumped in detail, the five criteria
will be asked of these events again; if a boundary emerges its name will probably be not `Return` but
something describing the money movement.

## Next step

The boundaries are set; next is the relationship between them.
[`04-context-map/`](../04-context-map/04-context-map.md) answers these questions: which context gives
what to which, what type is this relationship (`Customer–Supplier`, `Conformist`, `Anti-Corruption
Layer`), and where on the map external systems such as the marketplace, the shipping provider and the
invoicing integration stand.

One distinction is already clear: all nine of these contexts are ours; the marketplace, shipping and
invoice side are systems outside the boundary whose model we do not determine. The map's real work is to
draw that contact surface.
