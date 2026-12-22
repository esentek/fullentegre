# Domain Vision — FullEntegre

> **This document belongs to the problem space.** It answers *"what should be solved?"*; it does not answer *"how will it be solved in software?"*.
> It contains no bounded context, aggregate, table, endpoint or screen — none of these are decided at this stage.
> Everything written here would be true even if no software were ever built.

**Status:** rewritten after event storming phase 1 finished · **Last updated:** 2026-11-23

> [!IMPORTANT]
> This document looks forward: it contains goals and scope decisions. The business **as it stands today**
> is in the nine flow files under
> [`01-event-storming/01-flows/`](../01-event-storming/01-flows/). When the two conflict, the flow
> file prevails.

---

## 1. How this document came to be

The first step of Domain-Driven Design is not code but conversation. When a software team sits down with a business owner, the first task is not to draw a database schema but to understand the business itself. This document is the output of that conversation.

**The roles at the table:**

| Role | What they do |
|-----|----------|
| **Domain expert · business owner** | The single source of business rules. The person who personally runs the product and shipping operation at the company; explains how the business runs, where it gets stuck, why each decision was made. |
| **Software architect** | Sets the method, evaluates the proposals that come in, has the final word on architectural and design decisions. |
| **Interrogator** | Repeats back what they heard, turns the business into a model and proposes boundaries, flags contradictions, tests every "this is how it works" sentence with *"well, what happens in this case"*. |
| **Coding** | After the design is done, carries the given decisions into implementation. |

These roles are combined in one person in this project; the reason they are written separately is to make clear which hat is being worn at each step.

**Method:** no flat requirements list was given. Each point was opened up with question and answer. Two rules were enforced:

1. **No unknown business rule was filled in.** Every unknown point was marked as a *hot spot* and asked of the domain expert. No business rule in this document is a guess.
2. **Every item stated as "what sets us apart" was classified.** Some turned out to be a genuinely distinguishing business area; some were actually a constraint, some a goal. The three are not the same thing and mixing them up blows up the scope.

**Why the assistant domain-expert role exists:** in a real event storming session, the value often emerges at the moment *two domain experts cannot agree*. Here there is a single domain expert. To fill this gap the second role deliberately played the opposing side — interrogating not to confirm the claim, but to find where it would break.


---

## 2. The company and the business model

**Yazan Teknoloji** — an e-commerce-focused company that manufactures and does resale, both receives and provides dropshipping service, and does wholesale and retail sales.

The products it sells go out through four separate channels:

| Channel | How it works | Stock behavior today |
|-------|-------------|----------------------|
| **Marketplace** | There are three separate access levels (below). All the complexity is here. | Each marketplace deducts its own stock |
| **Website** | The company's own e-commerce site. | The site deducts its own stock, independent of the marketplaces |
| **Retail** | A customer coming into the shop. Cash or card; no invoice is issued, no record is kept. | No stock is deducted |
| **Wholesale** | A customer buying in bulk by phone or on site. Invoiced, with a current account. | No stock is deducted; after the product goes out, the shelf is counted |

None of the four channels knows the others' sales.

### Dropshipping — and the company standing on both sides of it

**Dropshipping** is a seller putting up for sale a product it does not hold; when an order comes, the product is prepared and shipped by the supplier. The seller keeps no warehouse and takes no stock risk; in return it also cannot see the product's real stock and trusts what the supplier reports.

The business owner's definition is shorter: **a dropshipping product is a product whose stock is not held.**

Yazan Teknoloji stands on both sides of this relationship:

- **As the receiving side:** it pulls supplier firms' XML product lists and puts them up for sale in its own marketplace accounts. These products are not in the company's warehouse; the stock information is read from the supplier.
- **As the providing side:** other sellers list the product it manufactures in their own marketplace accounts. When an order drops, the company prepares and ships the product; those sellers do not hold the product.

**The receiving side does not run at all today.** Dropshipping is the one area with no counterpart in the company's operations: there is no manually feasible way to determine the categories of the thousands of products coming from a supplier's XML list and put them up on the marketplaces. On the other four channels the software is taking over work that runs today; on the dropshipping side it is building work that has never been done.

For this reason **dropshipping product management and sales are inside FullEntegre's scope from the start** — not as the improvement of an existing business, but as a newly built capability.

### The three access levels on the marketplace channel

The company does not sell the product it makes only from its own accounts; different sellers also list the same product in their own marketplace accounts. But not every seller can be reached the same way:

| Level | Access | How the order is seen today |
|--------|--------|-------------------------------|
| **The company's own accounts** | Panel and API are ours | Each marketplace account's panel is logged into one by one |
| **Sellers whose panel we can access** | Panel and API are ours | Each of the seller's marketplace panels is logged into one by one |
| **Sellers whose panel we cannot access** | Neither panel nor API is ours | Not seen at all; the seller sends the shipping label via **WhatsApp** |

The sellers at the second and third levels are not the company's partners but its **customers**: they sell the company's product in their own accounts, and the company takes a commission from them. So the same party appears under two separate concepts — a customer on the sales side, a seller in the marketplace operation. Having their panel with us does not change this relationship, only the way the order reaches us.

The dump pushed this one step further: the same party can be a seller, a dropshipping customer and a wholesale customer **at the same time**, and today these capacities are not separated in any record.

Numbers can grow at every level: both a seller's number of marketplaces, and the number of sellers. Today there are three sellers and about eight marketplace accounts.

### The shape of the map

> The diagram below shows the **targeted structure**, not today. Today there is no single stock pool
> and no single operation screen either; retail sales have no record at all, and the wholesale sale's
> only record is the invoice, which is itself in an external application. Today's state is in the flow files.

```mermaid
flowchart TD
  YT("<b>YAZAN TEKNOLOJİ</b><br/>manufacturing · resale · dropshipping provider and receiver · wholesale · retail")

  YT --> PY["<b>MARKETPLACE</b><br/>three separate access levels"]
  YT --> WS["<b>WEBSITE</b><br/>our own site"]
  YT --> PR["<b>RETAIL</b><br/>customer coming into the shop · cash / card"]
  YT --> TP["<b>WHOLESALE</b><br/>by phone or on site · invoiced"]

  PY --> T1["<b>The company's own accounts</b><br/>Panel and API are ours<br/>Trendyol · Hepsiburada · N11 · Pazarama · +"]
  PY --> T2["<b>Sellers whose panel we can access</b><br/>Panel and API are ours<br/>each seller's number of marketplaces can grow · +"]
  PY --> T3["<b>Sellers whose panel we cannot access</b><br/>Neither panel nor API is ours<br/>number of sellers can grow · +"]

  T1 -->|pulled via API| H
  T2 -->|pulled via API| H
  T3 -->|entered into the system from the mobile app| H
  WS -->|pulled via API| H
  PR -->|barcode scanned with the phone| H
  TP -->|entered into the system by hand| H

  H["<b>GOAL · SINGLE STOCK POOL · SINGLE OPERATION SCREEN</b><br/>whichever channel it is sold from, it deducts from the same stock"]

  H --> O1[shipping label]
  H --> O2[stock deduction]
  H --> O3["customer · current record"]
```

---

## 3. The flow of a workday

**Morning: order collection.** Each marketplace account is walked through one by one. Each seller's account is open in a separate browser; a separate session is opened for each account, in each session an SMS or captcha verification is passed, orders are scanned, shipping labels are printed. Then on to the next account. Today this round is made **about eight times** — and it does not end with one pass: by the time the last seller is reached, a new order may have dropped for the first seller.

For sellers whose panel cannot be accessed, the flow is different: they send the shipping label via WhatsApp, the product is prepared by looking at the label and handed to the carrier — no record of that order remains at the company.

The product going out for cash from the shop and the product going out wholesale are also sales no integrator can see. Their deduction from stock is done by hand, and **that too is not always done**: in retail, once the shelf is noticed to be getting low, the marketplaces are logged into and the number is reduced; in wholesale, after the product goes out, the shelf is counted and the number found is written to all channels one by one. In the time that passes, the number on the marketplaces shows more than what actually exists; this is the nearest cause of an *order being cancelled because the stock is not on hand*.

**During the day: putting a product on the marketplace.** If a new product is to be put up for sale, separate work is done for each marketplace. Each marketplace has its own category tree and its own mandatory attributes; the same product goes into one category on Trendyol, another on Hepsiburada, a third on N11. When this mapping is done by hand, significant time goes per product. If mapped wrongly, the product falls into the *"not approved"* state on the marketplace — and finding which product is stuck on which marketplace and why becomes untraceable by hand once you go past a hundred products.

On the dropshipping side the same work is on a much larger scale: from a supplier's XML list, hundreds, sometimes more than a thousand products come at once. All of them need their category determined, their price computed and to be sent to the marketplace. Today this work cannot be done at all.

---

## 4. Bottlenecks

**First bottleneck: the round multiplies.** The problem is not the existence of panels but that the number of accounts to walk through is `seller × marketplace`. When a new seller arrives, sales grow, but so does the morning round. The business itself scales, the operation does not.

**Second bottleneck: stock is not whole.** The product sold on the marketplace and the product going out for cash from the shop empty the same shelf, but do not appear in the same place. Because classic integrators see only channels connected via API, shop and wholesale sales stay outside the stock calculation. The dump showed a deeper form of this too: the single number written to the panel hides three different realities — the product may be sitting ready on the shelf, it may not exist but its components do, or the semi-finished good may be being processed externally.

**Third bottleneck: the cost of putting a product on the marketplace.** Each marketplace wants a different category tree and different attributes for the same product. Manual mapping eats time per product; wrong mapping gets the product rejected on the marketplace and makes tracking impossible. At dropshipping scale (thousands of products) this work cannot be done by hand at all.

**Fourth bottleneck: loss of control.** On the dropshipping side the status of thousands of products will change by rules. The supplier's XML does not report changes, it always gives the full current list; a product leaving the list comes without a reason, and a product that left can also come back. Because a human does not make the decision, *why* it happened becomes unknowable.

**Fifth bottleneck: nothing's record is at the company.** The wholesale order's only record, the parties' only record and the goods receipt's only trace sit in the invoicing integration — that is, in an external application. The retail sale has no record at all. The component list is in people's heads. The subcontracting cycle has no record at all. Customer history exists only for the business owner's own marketplaces, and that too is external.

---

## 5. Why this software exists

The integrators on the market solve **one seller's many marketplaces**. What Yazan Teknoloji needs to solve is **multiple sellers' multiple marketplaces** — on top of that, three separate access levels and three sales channels that are not marketplaces.

FullEntegre's reason to exist:

> To gather the business of multiple sellers across multiple marketplaces onto a single screen; to deduct every sale — including the product going out for cash from the shop — from the same stock pool; and to be able to put both the company's own products and dropshipping products up on all marketplaces, without category mapping being a problem.

---

## 6. What sets us apart

The items below are **a hypothesis, not a decision.** Which of them is genuinely *core* will be decided in the subdomain classification.

### Core candidates

**Multi-seller marketplace operation.** The business unit being not `marketplace` but `(seller × marketplace)`. This is the thing no counterpart could be found for on the market.

**Multi-channel single stock pool.** All four channels — marketplace, website, retail, wholesale — deduct from the same pool. Classic integrators see only channels connected via API.

**Category and attribute mapping.** Solving the category difference between marketplaces with a different approach, not by calling AI per product the way common solutions do. *(The mechanism is not explained in this document — see §8.)*

**Cost-based pricing.** The marketplace's deductions (commission, withholding, service fee, shipping fee, brackets) depend on the price; the price in turn depends on the deductions. Therefore "the price that yields the target profit" cannot be found with a closed formula, it is converged on by iteration. The target profit is a threshold rule: above a certain sale price, a percentage margin; below it, a minimum amount. Classic methods (fixed coefficient, percentage add-on, carrying one marketplace's price to another) are also supported, but this calculation is the distinguishing one.

The dropshipping dump added one more input to this: the return cost falls to the company, not the supplier, and some suppliers do not accept returns at all.

### A constraint, not a subdomain

**FullEntegre does not lock the marketplace panel.** Some integrators ask the user not to touch the panel. In FullEntegre, an operation done from the panel does not break the system, and an operation done from the system does not break the panel. This is not a feature but a rule that pressures every design decision.

### A goal, not scope

**"Single panel."** Invoicing, shipping, marketplace, website — gathering all of them in one place is a desired direction, but it is unbounded. It is accepted as a goal, but as scope it is subject to the table in §8.

---

## 7. Measures of success

| Measure | Today | Goal |
|------|-------|------|
| Number of morning panel rounds | ~8 | 1 |
| All seller × marketplace orders appearing on a single screen | no | yes |
| Shipping labels coming out from a single place | no | yes |
| Number of sales channels deducting from stock | API channels | all four |
| Putting a product on all marketplaces | manual category mapping per marketplace | single operation |
| Dropshipping products going up on the marketplaces | cannot be done at all | done |
| Seeing a customer's history | walk eight panels | in one place |

Each marketplace's own order statuses also appear on this screen, in the form they have on their own marketplace — not converted to a canonical status, but alongside it.

---

## 8. Scope

| Area | Status |
|------|--------|
| Marketplace order collection (three access levels) | **In** |
| Shipping label and shipment preparation | **In** |
| Stock — single pool, four channels | **In** |
| Product/catalog, sending to the marketplace and status tracking | **In** |
| Category and attribute mapping | **In** |
| Dropshipping — both received and provided sides | **In** |
| Pricing — classic methods and cost-based calculation | **In** |
| Customer management | **In** |
| Invoicing — issuing invoices, e-invoice / e-archive | **Planned** |
| Adding more than one shipping provider to the system | **Planned** |
| Cloud deployment and mobile access | **Planned** |
| Identity and authorization | **Planned** |
| Accounting — ledger, declaration, trial balance | **Out** |
| Carrier operation — route, vehicle, branch, consignment | **Out** |

**What "planned" means:** the map becomes complete, the code does not. A planned area takes its place in this document and in the context map, but no empty module is opened in the code before its turn comes. The modules opened and left empty in the previous attempt are the reason for this rule.

**The shipping boundary:** FullEntegre does not *carry* shipments, it *orders* shipping. The carrier's own problems (route, vehicle, branch, consignment) are out of scope; the seller's shipment side (choosing provider and carrier, creating the shipment, barcode, tracking, return) is in scope.

There is a correction here: the company has no agreement with any carrier. There is no agreement with the intermediary shipping provider either — there is a membership, a balance is topped up, and on each shipment the carrier is chosen from among the prices that come back. So "carrier agreement management" as a piece of work does not exist today; what is planned is being able to add more than one shipping provider to the system.

**The closed-service decision:** the mechanism of category mapping and cost calculation runs in **a separate service** of FullEntegre; the main code base makes a request to that service behind a port. What makes the core the core is largely this service, so its mechanism is not shared in open source. Drawing the boundary here is also correct by design: the main application does not know *how* this calculation is done, it only asks and receives the answer.

---

## 9. Principles and constraints

1. **FullEntegre does not lock the marketplace panel.** An operation done from the panel does not break the system, nor does one done from the system break the panel. A user does not become unable to use their own marketplace panel just because they started using FullEntegre.
2. **Product data reflects both ways.** Price, stock, product information, product status — what changes in the system appears on the marketplace, what changes on the marketplace appears in the system. There is no one-way sending.
3. **The price of automation is a record.** If a decision is made by a rule rather than by a human, the reason is written down. If the status of thousands of products will change by rules, the answer to "why did this product get into this state" must be sitting somewhere. The scope and form of this record belong to the design stage.
4. **Single tenant, multiple sellers.** In the first stage the software works for this company alone. The word "customer" in this document means the end customer (marketplace, website, dropshipping, retail, wholesale customers), not the tenant. Multi-tenancy is out of scope.
5. **The local (FullEntegre) product and order status lives alongside the marketplace product and order status.** One is not converted into the other; the two appear together.
6. **No marketplace's model is accepted as canon.** Throughout the dump the measure was not four marketplaces but fifty: everything described must remain valid when the number of marketplaces grows. The same goes for suppliers.
7. **Credentials (API keys, passwords) are not written into any document, code or record.**

### The working environment — as a design constraint

In the first stage it runs on the local network: the backend on a computer in the office, users connected to the same network connect with a desktop application. The number of concurrent users is as many as the fingers on one hand; for this reason heavy concurrency protection (such as optimistic locking) is not needed. Cloud deployment and mobile access are planned but not in the first version.

### Users and roles

Two people use it today:

- **Operation:** order collection, shipping label, adding products, stock, dropshipping management.
- **Business owner:** follows their own panel, changes prices, joins campaigns, handles return requests and customer questions.

When the business grows, the product/shipping operation and the stock will pass to separate people. Because this is a point in the workflow where responsibility changes hands, it will be considered as a boundary hint in the design.

---

## Next step

Event storming's **phase 1 is done**: nine flow dumps are under
[`01-event-storming/01-flows/`](../01-event-storming/01-flows/).

Next are phase 2 (moving the events onto a single timeline) and phase 3 (clusters and pivotal
events, candidate boundaries). After that, in order: subdomain classification, bounded context
boundaries, context map, shared language glossary.
