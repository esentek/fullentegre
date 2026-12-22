# 02 · Subdomain classification

> **Last updated:** 24 November 2026

Phase 3's output was twelve candidate subdomains. The final list in this document was determined
through the exchange of ideas made as domain expert and developer over those candidates. Some of the
candidates merged into a single area, one was split in two, and two areas invisible because they had
no counterpart in the dump were added to the list. Which candidates each area came from is written
under its own heading.

The document's output is two things: **a final subdomain list of ten areas** and each area marked as
**core, supporting or generic**.

## The question asked here changes

In phase 3 the question was "into which parts does the business split" and the measure was where the
work done and responsibility change. In this step the question changes: **which area sets the company
apart from its competitors, which is merely necessary, which can be bought ready-made.** The measure
is no longer language or responsibility but competition.

In a business not every area is of equal value. Some are the very way that business makes money; some,
without which the business does not run but being good at them brings no competitive edge; and some,
whose problem is the same for everyone and has long been solved. DDD gives names to these three:

| Label | What it means | Practical consequence |
|---|---|---|
| **Core** | Where the company sets itself apart from its competitors. If poor work is done here, the business is lost. | The best effort goes here, it is not bought from outside |
| **Supporting** | Specific to the company but not distinguishing. Without it the business does not run, being good at it makes no difference. | The simplest form that works well enough is sufficient |
| **Generic** | The problem is the same for everyone; solved and being sold. | Not written, integrated |

The classification's only job is this: **to say where the effort goes.** If every area is core, none
is core.

### The measuring stick

The core decision depends on the question "according to whom" and two readings were possible:
according to the company's own competition, or according to FullEntegre's counterparts on the market
as a piece of software. The second was chosen. The reason is that the vision was already written with
that eye in §5: *the integrators on the market solve one seller's many marketplaces.*

So the question asked for each area is this: **does an integrator on the market already solve this
work, or is what FullEntegre does there absent in them?**

## Final list

| # | Area | English | Label |
|---|---|---|---|
| 1 | Marketplace and site connections | `Sales Platform Accounts` | **core** |
| 2 | Order management | `Order Management` | **core** |
| 3 | Catalog management | `Catalog Management` | **core** |
| 4 | Stock | `Inventory` | **core** |
| 5 | Manufacturing | `Manufacturing` | supporting |
| 6 | Dropship sourcing | `Dropship Sourcing` | supporting |
| 7 | Business partners | `Business Partner Management` | supporting |
| 8 | Shipping | `Shipping` | generic |
| 9 | Invoicing | `Invoicing` | generic |
| 10 | Identity and access | `Identity & Access` | generic |

```mermaid
flowchart TB
    subgraph CORE["Core — the areas that set the company apart"]
        direction LR
        C1[Marketplace and site<br/>connections]
        C2[Order management]
        C3[Catalog management]
        C4[Stock]
    end

    subgraph SUP["Supporting — necessary, not distinguishing"]
        direction LR
        S1[Manufacturing]
        S2[Dropship sourcing]
        S3[Business partners]
    end

    subgraph GEN["Generic — bought ready-made"]
        direction LR
        G1[Shipping]
        G2[Invoicing]
        G3[Identity and access]
    end

    CORE --> SUP --> GEN
```

---

## Core subdomains

Four areas were marked core. The common feature of all four is this: work that the integrators on the
market either do not do at all or do only for channels connectable via API, FullEntegre does for all
channels.

### 1 · Marketplace and site connections

**Which candidates it came from.** It was not a separate item on the candidate list. Its evidence sat
scattered in two places: in the language of the `Order collection` cluster (panel, session,
verification, round) and in flow 8's hot spot — there is no consolidated record showing which seller
has an account on which marketplace at the company, the information sits on the seller's own panel.

**The problem it handles.** The company's business runs not on a single marketplace but on multiple
sellers' accounts on multiple marketplaces. The access level of the relationship established with each
seller differs: the API of some can be obtained, some allow only panel access, some have neither. This
level directly determines through which door that seller's order will come. Websites too are a
connection of the same kind; the work to be done when a second site is added in the future turns into
the same work as adding a new seller account.

Today this information has no counterpart at the company. Which seller has an account where and how
that account is accessed is a record no one keeps.

**Why core.** The integrators on the market solve one seller's many marketplaces; there is no ready
counterpart when the multiplied axis is the seller. The company's actual business is also bulk
dropshipping supply, that is, having sellers sell the company's own product without stock. The unit of
this business is exactly the `(seller × marketplace)` pair and its owner is this area.

**The part that carries the core:** the `(seller × marketplace)` axis itself and which access level is
valid for each pair.

### 2 · Order management

**Which candidates it came from.** Three candidates merged here: `Order collection`, `Package` and
`Deviations`. Package preparation had stood as a separate candidate because it has its own rules;
cancellation and return had been left as open questions in phase 3. Both were gathered into a single
area because they are the continuation of the same order's life.

**The problem it handles.** The order comes from four sales channels and three access levels, but
today there is no single order concept. Marketplace and website orders are formed in their own
systems. In wholesale the order is taken verbally and written nowhere; its written form arises only as
an invoice line when the invoice is issued. In the shop sale no order record is kept at all. For
sellers whose panel cannot be accessed, the order comes not as an order but as a shipping label
arriving via WhatsApp.

To see the order, the panels are walked through every morning and the number of accounts to walk
through grows not with sales volume but with the number of sellers. The work that follows the order is
also in this area: the preparation decision, the package being formed and split when needed, the label
being printed, the package being prepared from scratch when the cargo code becomes invalid,
cancellation and return.

**Why core.** What is distinguishing is not gathering the orders onto a single screen; every
integrator does that. What is distinguishing is that **the API is not required for the order to enter
the system.** An integrator on the market takes the order only from the API; if there is no API, that
order does not exist for it. In FullEntegre, whichever door the order comes through — from the API,
from the panel, by scanning a barcode, entered by hand, or from a label dropping to the mobile app —
it binds to the same concept.

The area's hardest case is also where the core stands: the order of the seller whose panel cannot be
accessed. Because in three channels there is no order record at all today, this area does not improve
an existing work, it builds a concept that does not exist at all.

**The part that carries the core:** order entry from channels without an API; a single order concept
whatever the mechanism.

### 3 · Catalog management

**Which candidates it came from.** Two candidates merged: `Catalog` and `The ad living on the
marketplace`. During the discussion a separate `Pricing` area was also proposed and then included in
this area; the rationale is in the *Decisions* section below.

**The problem it handles.** The product's sellable description — its name, image, barcode, category,
attributes, variants — is prepared once, then entered separately into each sales channel. The hard
part is the category and the mandatory attributes: each marketplace has its own category tree and its
own mandatory field list, so the mapping is done by hand per marketplace. This is also the reason
dropshipping products have never been able to be put up on any marketplace to date.

The ad, after being sent to the marketplace, lives its own life there: it enters approval, is approved
or rejected, revision is requested, it is deactivated, archived. The same product may be put up for
sale on one marketplace and not on another.

Price too sits in this area. The sale price can differ per marketplace, because each marketplace's
deduction differs. The cost-based calculation is done in Excel today and entered into the panel by
hand; because the deduction depends on the price and the price on the deduction, the calculation is
not solved with a closed formula.

**Why core.** The catalog itself — name, image, barcode, variant — exists in every integrator and is
not distinguishing. What is distinguishing is two parts: solving the category and attribute difference
between marketplaces, and finding the sale price that yields the target profit under the deductions.
Vision §8 had written that the mechanism of these two would run in a separate service, behind a port,
and that what makes the core the core is largely that service.

**The part that carries the core:** category and attribute mapping; the cost-based price calculation.

### 4 · Stock

**Which candidates it came from.** The `Stock` candidate came as is. On top of it, the **goods
receipt** that sat inside the `Production and sourcing` cluster on the candidate list was added.

**The problem it handles.** There are five kinds of thing that have stock: sellable product,
component, semi-finished good, product packaging, and shipping packaging and consumable. Only one of
these has a written number — the quantity entered by hand into the panels — and that number too
derives from the others: how many a component-based product can be sold is found by looking at the
components sitting on the shelf.

Because no regular count is done, there is a constant drift between the number written to the panel and
the real one on the shelf. A separate quantity sits on each panel and none knows the others; when one
changes the others are corrected by hand. The product going out for cash from the shop and the product
sold wholesale are deducted from nowhere.

**Why core.** Stock tracking itself is not distinguishing; it exists in classic integrators too. What
is distinguishing is that **all four sales channels deduct from the same pool** — including the product
going out for cash from the shop and the wholesale sale. Classic integrators see only channels
connected via API, the other two are outside their field of view. The second distinguishing point is
that in a component-based product the quantity derives from the bill of materials.

**The part that carries the core:** four channels deducting from a single pool; the quantity deriving
from the bill of materials.

---

## Supporting subdomains

Three areas are supporting. All three are specific to the company, all three are such that the
business does not run without them, but none determines the company's competition. Two of them feed
the core areas.

### 5 · Manufacturing

**Which candidates it came from.** From the `Production and sourcing` candidate, with goods receipt
removed.

**The problem it handles.** The company creates some of the products it sells itself. Some products are
assembled from their components, some are manufactured from a semi-finished good sent to
subcontracting. This area's job is not to hold quantities but to know **the recipe and the
transformation**: how many of which components a product is made of, which product comes out of which
semi-finished good, how much of it becomes scrap in the transformation.

Today the bill of materials is written nowhere. The question "how many of this product can be prepared"
can be answered only in the head. Because the quantity going to and coming back from subcontracting is
also not written, it is not known how much of the semi-finished good will come back while it is at
subcontracting.

**Why supporting.** Its vocabulary is the only vocabulary of its own within the whole business;
semi-finished good, component, subcontracting, scrap, bill of materials occur in no other area. So as
an area it is solid. But what determines the company's competition is not its manufacturing: it knows
no sales channel, it is not affected if the number of channels grows. In return it feeds two core
areas — the bill of materials to `Stock`, the cost to the price calculation in `Catalog`.

### 6 · Dropship sourcing

**Which candidates it came from.** Two candidates merged: `Supplier catalog` and `Dropship
procurement`. In both the other party is the same, the business relationship is the same, the language
is the same; one is the data end of that relationship, the other the order end.

**The problem it handles.** The company does not sell only its own product; it establishes a
dealership with a supplier and sells their products too. The product never comes into being at the
company, it arrives as an XML row. The supplier's format is not standard, there is no change
notification, price and quantity can change without notice. The incoming quantity is the supplier's
declaration; the company can neither verify nor change it.

When an order comes the product is not taken off the shelf, it is bought from the supplier: the
products are added to the cart on their site, payment is made, the cargo code is entered to them as a
dispatch instruction. On the return side the risk stays with the company, some suppliers do not accept
returns at all.

The area's structural job is to translate the supplier's world into the company's world. As long as
the translation is done here, `Catalog management` does not have to know that a thing called a supplier
exists.

**Why supporting.** XML integration is a common feature on the market, not distinguishing. What is
distinguishing is the dropshipping product being able to go up on all marketplaces, and what provides
that is category mapping — that is, the core part of `Catalog management`. The part that falls to this
area is the two ends before entering and after leaving the common flow.

### 7 · Business partners

**Which candidates it came from.** From the `Parties and identity` candidate; the second half of the
name fell, the scope stayed the same.

**The problem it handles.** Everyone with a relationship with the company sits today in a single record
type: current account. The seller, the dropshipping seller, the wholesale buyer, the end customer, the
supplier and the subcontractor are all the same type. There is no concept called role, whereas the same
person can carry several roles at once; a seller can also be a wholesale customer and this appears
nowhere. The company is itself a party too — it needs its own record as the issuing party on the
invoice and as the true owner of the API connections.

The area's rule is two sentences: **a party is a single record; role is a separate concept and a party
can carry several roles at once.** The company's role is `owner` (`Owner`); there is only one in each
installation.

The second job is to link the records of the same party in different places. The site membership is
separate, the customer dropping from the marketplace is separate, the current account is separate, and
there is no common key among them. To see a customer's history, eight panels are walked through today.

**Why supporting.** Cross-channel customer recognition is a distinguishing part, but because there is
no common key it does not give a definite result and is not weighty enough to make the whole area core.
The reason the area stands on its own is this: almost every area touches it — the supplier at goods
receipt, the subcontractor in subcontracting, the customer in the order, the current account in the
invoice — but none can own it. If a commonly used record is buried inside one of them, the others
become dependent on it.

---

## Generic subdomains

Three areas are generic. All three are necessary, but the problem of all three is not specific to the
company; their solutions exist on the market.

### 8 · Shipping

**Which candidates it came from.** From the `Shipment` candidate. The name changed, because the area
covers both the carriers and the shipping provider that offers several carriers together.

**The problem it handles.** The package going out. The shipment is created today by hand through the
shipping provider, the product and desi information is entered each time, the carrier is chosen from
among the prices that come back. The cargo code can be produced by four separate parties and the moment
the code is born shifts by marketplace: on some as soon as the order drops, on some once the package is
prepared. When the code becomes invalid the label stuck on the package also becomes invalid.

**Why generic.** The shipping provider is a ready service and most of the area's events are produced not
by the company but by that service and the carriers; what the company does is send requests and make
selections. The boundary the vision drew is also here: FullEntegre does not carry shipments, it orders
shipping.

### 9 · Invoicing

**Which candidates it came from.** From the `Documents and money` candidate. The name was narrowed,
because the money side — collection, payment, current-account balance — has not been dumped at all and
a name saying "money" promises a capability not in hand.

**Its status: empty for now.** The invoice flow was left to the very end in the dump; in the flow list
the tenth row stands as "not handled for now". The area takes its place on the map, its content is
filled in when its turn comes.

**Why generic.** Invoicing is a solved problem and the company already uses it from outside today. What
to watch here is not the label itself but its consequence: today that external application carries three
more responsibilities alongside the invoice — the parties' only record, the wholesale order's only
written form and the goods receipt's only trace. The generic label makes reclaiming these three
mandatory. The only thing that should stay outside is the invoice itself.

### 10 · Identity and access

**Which candidates it came from.** It was not on the candidate list. There is no counterpart in the
dump, because there is no system; it stood as "planned" in the scope table of vision §8.

**The problem it handles.** Who the people using the application are, which role they carry and what
they can access. Today two people use it and both access everything. The vision wrote that when the
business grows the product/shipping operation and the stock will pass to separate people; at that point
who can see and change what needs to have a counterpart.

The users are the company's own employees. The sellers are the subject of this application, not its
users; by the vision's fourth principle the software works for a single tenant.

**Why generic.** Authentication is a completely solved problem. Part of the authorization carries
business knowledge — like who can change the price — but this too does not take the area out of generic;
the rules themselves come from the relevant areas, this area solves only the "who" question.

---

## From the candidate list to here

| Candidate in phase 3 | Where it went |
|---|---|
| Order collection | 2 · Order management — the connection side was separated into 1 |
| Package | 2 · Order management |
| Deviations | 2 · Order management |
| Catalog | 3 · Catalog management |
| The ad living on the marketplace | 3 · Catalog management |
| Stock | 4 · Stock |
| Production and sourcing | 5 · Manufacturing — goods receipt moved to 4 |
| Supplier catalog | 6 · Dropship sourcing |
| Dropship procurement | 6 · Dropship sourcing |
| Parties and identity | 7 · Business partners |
| Shipment | 8 · Shipping |
| Documents and money | 9 · Invoicing |
| *(was not a candidate)* | 1 · Marketplace and site connections |
| *(was not a candidate)* | 10 · Identity and access |

## The vision's core hypothesis was tested

Vision §6 wrote four items as core candidates and noted that these were a hypothesis, the decision to
be made in this step. All four stood:

| Hypothesis in the vision | Result |
|---|---|
| Multi-seller marketplace operation | Confirmed, **split in two**: managing the connections (1) and collecting the order (2) |
| Multi-channel single stock pool | Confirmed — 4 |
| Category and attribute mapping | Confirmed — the core part of 3 |
| Cost-based pricing | Confirmed — the second core part of 3 |

The hypothesis being fully confirmed was not an expected result; the reason it was confirmed is that
the vision wrote these carefully from the start. The only change is the first item being split into two
separate areas: recording the connections and collecting the order are not the same work, but the
second does not run without the first.

## Decisions and their rationales

The decisions below are the answers to the open questions phase 3 left, or preferences going beyond
the documents. They stand here together with their rationales.

**Catalog was not split.** Phase 3 had placed the `Catalog` cluster among those showing cracks: on the
marketplace the category is selected from a ready tree and a mandatory attribute list comes, on the
site the company owns the tree; the variant too behaves oppositely in the two. Even so the area was not
split, and the ad life cycle and price were added to it. The rationale: this crack is a **model**
difference, that is, the same work being met under the different constraints of two target systems. A
model difference splits not the subdomain but the bounded context; the decision belongs to the
`03-bounded-contexts/` step.

**Pricing did not become a separate area.** During the discussion a separate `Pricing` area was
proposed. The reason it was dropped is this: in most channels the price is not computed but a given
input — in wholesale it is told at that moment according to the customer and quantity, in the shop it is
given verbally, for its own products it is computed in Excel and entered into the panel by hand. What
deserves to stand on its own is not the price itself but the calculation that finds the price yielding
the target profit under the deductions. That calculation stands as the core part of `Catalog
management` and its mechanism will run in a separate service anyway.

**Cancellation and return entered order management.** Phase 3 had left this as an open question: a
single cluster, or each channel its own deviation side? The decision was a single area, because the work
done is the continuation of the same order's life. There being three separate money paths per channel is
a model difference and that difference moves to the bounded context discussion.

**The return decision and the return shipment are separate.** The vision, when describing the shipping
boundary, counts the return within the shipment side. Here the two were separated: evaluating the return
request and its outcome are in `Order management`, carrying the return package is in `Shipping`.

**Goods receipt moved to stock.** On the candidate list it was inside the `Production and sourcing`
cluster. The bought goods arriving and being placed on the shelf is not a manufacturing work but a stock
inflow; it also happens for the resale product, which has nothing to do with manufacturing. With this
move two areas are cleanly separated: `Stock` holds the quantity of each kind, `Manufacturing` holds the
recipe and the transformation.

**Dropshipping is not a separate area.** The company stands on both sides of dropshipping and the two
fall in separate places. The side the company receives is in `Dropship sourcing`. The side it provides
does not require a separate area: a seller selling the company's product without stock is the same
business relationship whatever the access level; its connection is in 1, its order in 2, its product in
3, its current account in 7. If publishing our own catalog as XML comes up in the future, this too opens
no new area, it enters the existing connection area as a connection type.

**Multi-tenancy is out of scope.** By the vision's fourth principle the software works for a single
tenant; the sellers are the subject of the system, not its users. A side consequence of this decision is
worth noting: because the business unit is set up as `(seller × marketplace)` from the start, if a
multi-tenant version comes up in the future only two areas are affected — `Identity and access` and
`Marketplace and site connections`. The other eight areas do not change.

## Level of evidence

Three areas should not be read with the same weight as the others:

| Area | Evidence status |
|---|---|
| **Dropship sourcing** | The observation rests on a five-product trial. The process does not run today; the vision wrote this not as the improvement of an existing work but as a newly built capability. It is expected to change at the first real use. |
| **Identity and access** | Today there are two people and both access everything. The role distinction is not an observation but a forecast. |
| **Invoicing** | Its content has not been dumped at all. |

## Items going to the glossary

Four term decisions came out of this step; they will be the first entries of the `05-glossary/` step.

- **Order** is a single concept and the shop sale also starts an order. Definition: a commitment that
  creates an outflow of goods to a customer; irrespective of which door it came through.
- **Dropshipping** is used for two opposite roles: the side the company provides and the side it
  receives. It is not written alone, which side is meant is stated.
- **Party** is single, **role** is plural. The same party can carry several roles at once.
- **Product** means three separate things: physical product, catalog record and ad.

## Next step

This list's output becomes the input of the [`03-bounded-contexts/`](../03-bounded-contexts/03-bounded-contexts.md) step. There the question asked changes
again: no longer "which area is distinguishing" but **"where should the boundary pass and which model
should be built."** The measure changes too; not competition but model and language consistency.

Three discussions deliberately deferred in this step move there: whether the catalog should be split
between the marketplace and the site, the return's money paths that diverge per channel, and whether
`Order management` wants to split because it carries three jobs at once.
