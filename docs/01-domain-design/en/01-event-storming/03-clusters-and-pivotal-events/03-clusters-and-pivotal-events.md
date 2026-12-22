# 03 · Clusters and pivotal events

> Phase 3 · **Last updated:** 23 November 2026

In phase 1 the events were dumped flow by flow, in phase 2 they were arranged onto a single timeline.
We have 305 events and all of them sit on the same plane. This step's work is to split that plane —
but not in time, **in the work done and in responsibility.**

Its output is a single thing: **the candidate subdomain list.** That is, the form in which the
business's division into parts is written, together with its evidence.

## Why this step comes before the subdomain classification

A subdomain is discovered, not invented. To discover it, evidence is needed: where the work changes
hands, who makes the decision, which word means what where. The step that produces that evidence is
this one.

If the reverse were done — if the subdomain list were drawn up first — the list would come not from
observation but from intuition. It would be a division that sounds right, such as "product
management, order management, stock management", but rests on nothing; the errors of the current
structure would also be taken in from the start.

There are three questions, their measures differ, so they are answered in three separate steps:

| Question | Measure | Where |
|---|---|---|
| Into which subdomains does the business split? | the change of the work done and of responsibility | this document |
| Which subdomain sets the company apart from its competitors? | competition; is there a ready counterpart on the market | `02-subdomain-classification/` |
| Where should the boundary pass, which model should be built? | model consistency, integration realities | `03-bounded-contexts/` |

This document does only the first row. Neither the core decision nor the boundary decision is made
here, because their measures differ.

## How we proceed

Four steps, in order:

**First we split the line into phases.** On the timeline there are points such that what comes before
and after does not resemble each other — the words spoken change, the party doing the work changes.
These are called pivotal events and they are the most natural way to split the line into coarse
pieces.

**Then we look at the words.** We take the six words occurring most in the business and extract what
each of them means where. This is the evidence we will use when testing the clusters.

**Then we cluster the events.** We bring together events that are part of the same work and whose
responsibility sits in the same place, then put each cluster through three tests.

**Finally we name the remaining clusters** and write why each stands on its own. That list becomes
the candidate subdomain list.

---

## 1 · Pivotal events

A pivotal event is a point where the process changes direction. A vertical line is drawn somewhere on
the timeline and it is asked: are the words spoken to the left of this line also valid to the right,
is the party doing the work the same, is the decision with the same person, does a completely
different process begin afterward? If several of these change at once, that event is pivotal.

There is no strict rule; we call pivotal the points we think are important. Their usefulness is this:
the places where the work diverges often sit on top of these points.

### The seven points that split the line

**`Product became ready for sale and was stocked`**

The words spoken to its left: semi-finished good, component, subcontracting, scrap, bill of materials.
To its right: product, quantity, ad, category, barcode. There is an actor called subcontractor on the
left, none at all on the right. The work done on the left is to manufacture, on the right to sell. The
manufacturing world closes here.

**`Product put up for sale`**

To its left there is a product but an order cannot come. To its right it can. This is the door where
the product line and the order line touch each other.

**`Order created on the marketplace` · `Order created on the site`**

To its left there is no commitment. To its right there is a customer, a dispatch deadline that has
begun running and a deducted stock. The obligation is born here and the party that bears it is not us.

**`On some marketplaces the cargo code was created`**

The sharpest point on the line. To its left the order is an abstract record, to its right there is a
physical package identity and everything below binds to it: label, package split, delivery tracking,
return. Its evidence sits inside the dump — when the code becomes invalid the printed label also
becomes invalid and the package is prepared from scratch. If the lower part is this dependent on the
upper, there is a joint there.

**`Order taken into processing / package created / approved`**

To its left the order is still free, to its right committed to dispatch. Breaking it requires
permission and some marketplaces do not give this permission. The point where undoing becomes hard.

**`Package received`**

To its left the package is in our hands, we can change anything. To its right it is in the carrier's
hands, we only watch. The moment control leaves the company.

**`Package delivered to the customer`**

It closes the order. The only thing left to its right is deviation: return, missing item, loss.

### Three disputed points

In these three, one of the criteria holds and another does not. Whether they count as pivotal is open.

**`Product sent for approval`** · The product's fate passes to the marketplace here, that is,
responsibility changes hands. But the language does not change; on both sides category, attribute,
barcode are spoken. The start of a separate phase, or a status change within the same phase?

**`Invoice issued`** · A legal record of the sale outside the company is formed here and the only
trace of several things is this invoice. But the event is almost invisible: there is no work done by
hand, no one waits. Is it heavy enough to be pivotal?

**`Customer handed the product to the carrier`** · It starts the reverse flow. But it goes to three
different outcomes across three channels — on the marketplace the marketplace refunds the money, on
the site the company, in dropshipping the supplier to the company and the company to the customer.
There is no single world behind it. One pivotal, or three?

### A pivotal event's place shifts by marketplace

The order between `On some marketplaces the cargo code was created` and `Order taken into processing`
is not fixed. On some marketplaces the code is born the moment the order drops, on some when the
package is prepared. So the two pivotal events overlap on some marketplaces, while on others a whole
preparation phase stands between them.

This is an observation that directly pressures the design: a model that assumes the existence of the
cargo code as a precondition will not work on some marketplaces.

---

## 2 · The differences beneath the same word

This section gathers evidence. We take the six words occurring most in the business and extract what
each means where. The aim is to have something measurable in hand when building the clusters.

That this is an observation matters, because it is what keeps us in the problem space: the party
speaking those words is not the software but the people running the business. If the person in the
warehouse means one thing by "stock" and the person opening the ad means something else by the same
word, this difference does not arise from the software; it is there even if no software is ever built.

After going through the six words, this needs to be seen: **they are not all the same kind of
finding.** In some, the word really means two unrelated things — then the work diverges there. In
some, the word means a single thing but its record is missing, its owner uncertain or its role not
separated — then there is not a divergence but a problem to be solved within that area. At the start
of each word it is written which it is.

### "Product" — a real divergence

The word product means three unrelated things. The three have different owners, different life
cycles, different identities.

| Meaning | What it means | Where it occurs |
|---|---|---|
| **Physical product** | The thing on the shelf; it has a type according to how it came into being | the production and stock side |
| **Catalog record** | The sellable description of the product: name, description, image, barcode, category, attribute | our own catalog work; the supplier's XML is this in a form belonging to someone else |
| **Ad** | The record living on the marketplace, subject to approval, with its own status | the marketplace panels |

**Physical product.** The thing on the shelf. It has a type according to how it came into being:
resale, component-based or manufactured from a semi-finished good. It has a type but no status — a
product sitting on the shelf is not "in approval" or "passive".

**Catalog record.** The sellable description of the product. It has neither a type nor a status; only
a description. The row coming from the supplier's XML is also a catalog record, but someone else's
record: the company cannot change it and cannot know whether its content is correct.

**Ad.** The record living on the marketplace. It has a status — in approval, on sale, passive, in
archive — but no type. It lives separately on each marketplace; the same product may be approved on
one marketplace and not approved on another. Its identity is not fixed either: when a product that
can in no way be put up for sale is re-added with a different barcode, the same physical product ends
up with more than one ad and more than one barcode. It also diverges on the variant — on the
marketplace each variant is a separate ad, on the site a single record.

**The difference among the three is visible at a glance:** the physical product has a type but no
status, the ad has a status but no type, the catalog record has neither. This is the only word among
the six that shows the work really diverging.

### "Stock" — a single concept, a missing record

The word stock means the same thing everywhere: how many of a thing there are on hand. There is no
divergence. But that "thing" can be five separate kinds, and only one of them has a written number.

| Stock of what | Written number | How it is known |
|---|---|---|
| **Sellable product** | Yes — on the marketplace and site panels | Written to the panel by hand |
| **Component** | No | Noticed getting low on the shelf by eye |
| **Semi-finished good** | No | Sits on the shelf; once it goes out, none at all |
| **Product packaging** | No | Behaves like part of the bill of materials but is not counted |
| **Shipping packaging and consumable** | No | Noticed getting low by eye |
| **Dropshipping product** | Not at the company, in the supplier's XML | The supplier reports it |

**Sellable product.** A quantity is entered by hand into every marketplace panel and the site panel;
this is the only number the customer sees and that is written. It sits separately on each panel and
none knows the others, so when one changes the others are corrected by hand — when not corrected, the
panels show more than there really is. Because no regular count is done either, there is a constant
drift between the number written to the panel and the real one on the shelf.

**Component.** Sits separately from the products on the shelf. Its quantity is written nowhere; when
noticed getting low by eye it is ordered. The same component can go into more than one product, so
when a component gets low the sellable quantity of all affected products drops together — but this
link appears nowhere.

**Semi-finished good.** Sits on the shelf, leaves it when it goes to subcontracting, and its outflow
is written nowhere. While out it is neither on hand nor in the record; how many will come back is not
known in advance either, because cutting and scrap change the quantity.

**Product packaging.** Part of what is sold — the manufactured product is put into the box and shipped
with the box. So it behaves like the other items in the bill of materials, but like them it too is
not counted.

**Shipping packaging and consumable.** Shipping bag, tape, label paper, gift. It cannot be said for
which product these are spent; they are consumed on every shipment and cannot be bound to a single
product. Their stock too is tracked by eye.

**Dropshipping product.** Never at the company, so its stock is not held either. A quantity comes in
the supplier's XML but this is the supplier's declaration, not the company's; the company can neither
verify nor change it.

**Two things appear at once.** First: only one of the five kinds has a written number, the rest are
tracked entirely by eye. Second, the heavier one: that single written number is not independent. In a
component-based product the sellable quantity is a result of the unwritten component quantities. So
the written number derives from unwritten numbers — the top of a pyramid whose base is unrecorded.

On top of that, the single number does not separate the state behind it either: the same quantity may
mean the ready product, the components awaiting assembly, or the semi-finished good at
subcontracting. The person looking at the panel cannot see which it is.

### "Order" — a single concept, no record at all in one channel

Order means the same thing everywhere: a party wanting a product. There is no divergence, but whether
a record exists varies entirely by channel.

| Where | Its record | What differs |
|---|---|---|
| **Marketplace** | The marketplace creates it | It has its own status set and dispatch deadline; a penalty comes if exceeded |
| **Website** | The site creates it | There is a status but it is selected by hand; no dispatch deadline |
| **Wholesale** | **No record at all** | Taken verbally; its written form arises later as an invoice line |
| **Retail** | The word is never used | There is a sale, no order |
| **Dropshipping** | A marketplace or site record | In return the company gives the supplier a second order; there the customer is the company itself |

**Marketplace and website.** Both produce the channel's own record. The dispatch-deadline and status
difference between them is a variation, not a difference in meaning.

**Wholesale.** The order itself is written nowhere. What was asked for and what price was given sit
only in the conversation; they reach a written form only when the invoice is issued, as an invoice
line. So between the order and the invoice there is nothing to track.

**Retail.** No order is formed at all. The customer comes, takes the product, leaves; the sale has no
record either.

**Dropshipping.** The customer side is the same as a marketplace or site order. What differs is the
second order that arises in return: the company enters the supplier's site, adds the products to the
cart, pays, enters the cargo code. Here the customer party is the company itself and no approval comes
back either — the only thing that comes is the payment email.

### "Cargo code" — a single concept, four separate producers

The cargo code means almost the same thing everywhere: the identity that defines the package in the
transport network. What changes is not its meaning but who produces it.

| Who produces it | Where |
|---|---|
| Marketplace | In the marketplace order |
| Shipping provider | In the site order and the split second package |
| Seller | In the order of sellers whose panel we cannot access |
| Company | Only in the missing-item shipment |
| — | In dropshipping the code is given to the supplier; its meaning shifts here |

**Four separate parties produce it, the company only in one.** In the marketplace order the
marketplace gives the code, in the site order the shipping provider, for a seller whose panel we
cannot access the seller themselves. The only case in which the company produces its own code is the
missing-item shipment. In everything else the code comes from outside and the company has to conform
to it.

**The moment the code is born is not fixed either.** On some marketplaces it is born the moment the
order drops, on some once the package is prepared. When the code becomes invalid the label stuck on
the package also becomes invalid and the package is prepared from scratch.

**The only place the meaning shifts is dropshipping.** There the code ceases to be an identity and
turns into a dispatch instruction given to the supplier: the supplier ships with that code and the
recipient and address information is carried inside the code. Nothing about the customer is entered
on the supplier's site, the only thing entered is the code.

### "Party" — a single concept, four roles, a single record

In the word party there is no shift of meaning; it means the same thing everywhere — a person or firm
doing business with the company. What shifts is the role.

| Role | When this name is used |
|---|---|
| **Seller** | Sells the company's product in their own marketplace account |
| **Customer** | Buys product from the company |
| **Dropshipping customer** | Sells the company's product without holding stock |
| **Supplier** | Sells product or material to the company |

**Seller.** The name used in the marketplace operation. Lists the company's product in their own
account; their panel may or may not be with the company, the company takes a commission from them.

**Customer.** The name used on the sales side. The end customer, the wholesale buyer and the sellers
themselves are all called by this name, because all of them buy product from the company.

**Dropshipping customer.** A seller who sells the company's product without holding it. A name
separate from seller but not a separate party.

**Supplier.** The party that sells to the company. There are two separate suppliers here and they must
not be confused: the supplier selling product and material, and the dropshipping XML supplier.

**All four sit in the same record.** In the invoicing integration, the only record place, they are all
the same type: current account. The same person can be a seller, a dropshipping customer and a
wholesale customer at the same time, and these capacities are separated nowhere. So what is missing is
not the word being split in two, but the role not existing as a concept at all.

### "Price" — a single concept, three roles

Price everywhere means an amount. The divergence is in the work the amount does.

| Role | What it means | Where it occurs |
|---|---|---|
| **Sale price** | The amount the customer pays | marketplace, site, wholesale, retail |
| **Purchase price** | The amount the company pays the supplier | production and sourcing, dropshipping |
| **Reference price** | An amount not sold, standing only for display | website, the supplier's XML |

**Sale price.** It can differ per marketplace, because each marketplace's commission differs. In
wholesale there is no fixed list, the price is given at that moment according to the customer and the
quantity; in retail it is told verbally. In dropshipping it is kept fixed.

**Purchase price.** Born at goods receipt on the production and sourcing side. Volatile in
dropshipping: it can change between the moment the order drops to the company and the moment it is
passed to the supplier, and the valid one is the current price.

**Reference price.** On the site the non-discounted price and the list price are entered as separate
fields. In the supplier's XML too several prices come; the company takes the listing price from among
them and sets its own price accordingly.

**The real divergence is between sale and purchase.** The sale price differing per channel is not a
difference in meaning, but the same amount carrying a separate value per channel. Sale and purchase,
on the other hand, are really two separate jobs: one is kept fixed, the other is not under the
company's control. Cost-based pricing stands exactly between these two.

### The sum of the six words

| Word | Kind of finding | Does it show the work diverging |
|---|---|---|
| **Product** | A real divergence — three unrelated things | **Yes** |
| **Stock** | A single concept, only one of five kinds has a record | No — a missing record |
| **Order** | A single concept, no record at all in one channel | No — a missing record |
| **Cargo code** | A single concept, four separate producers | No — scattered ownership |
| **Party** | A single concept, four roles, a single record | No — a missing concept |
| **Price** | A single concept, three roles | No — a missing role distinction |

A result that is the opposite of what was expected. Of the six words only one shows the work
diverging; the remaining five show **the gaps within the same work.** This will serve us when
building the clusters: if the word finding does not show a divergence, the events in which that word
occurs are gathered into a single cluster rather than split.

The solution to the five also goes separately to the next steps; in particular the role and price
distinctions will be the first entries of the shared language glossary (`05-glossary/`).

---

## 3 · Event clusters

This section brings together the 305 events — but not by flow. The measure of their standing together
is **that they are part of the same work and that responsibility sits in the same place.** Language is
also where the cluster is tested: if the words within the cluster mean a single thing, the cluster is
solid; if they do not, that cluster wants to be split.

I put each cluster through three questions: does it speak a single language, is its responsibility in
a single place, does it stand when the number of channels or marketplaces grows. The third is
especially important for us, because the measure is not four marketplaces but fifty.

I also ran this check: if a cluster sits exactly one-to-one on a single flow file, I looked for its
rationale. Otherwise what was discovered would be not the business's own division but the choice we
made in splitting the flows in phase 1.

| Cluster | Which events it gathers | The language it speaks | Responsibility |
|---|---|---|---|
| **Production and sourcing** | The product coming into being; all three product types, goods receipt, the subcontracting cycle | semi-finished good, component, subcontracting, scrap, bill of materials, goods receipt | us, subcontractor, supplier |
| **Catalog** | Preparing the product's sellable description and entering it into the channels | name, image, barcode, category, attribute, variant, brand, display, SEO | us; the marketplace gives the attribute list |
| **The ad living on the marketplace** | Approval, revision, delisting, deactivation, archive, deletion | approval, revision, violation, passive, archive, status | almost all marketplace |
| **Supplier catalog** | The XML arriving and changing, the dealership relationship | XML, dealership, link, supplier category, supplier barcode | supplier |
| **Order collection** | The order being born, walking the panels, being seen, being approved | panel, session, verification, round, order list, awaiting approval | us; the order comes from the marketplace and the site |
| **Package** | The preparation decision, splitting, physical preparation, breaking down the package | package, split, label, group, taking into processing | us; the marketplace gives permission |
| **Shipment** | Creating the shipment, fetching prices, carrier selection, transport, delivery tracking | shipment, desi, balance, carrier, shipping provider, tracking | shipping provider and carrier |
| **Dropship procurement** | Passing the order to the supplier, giving the cargo code, return | cart, payment, cargo code, payment email, return amount | us and supplier |
| **Stock** | Shelf, count, scrap, inflow and outflow not being written, panel synchronization, consumable | shelf, quantity, count, scrap, inflow, outflow, low stock | only us |
| **Parties and identity** | Opening the party record, trying to recognize the customer | current account, legal name, tax number, customer history | us and the invoicing integration |
| **Documents and money** | Issuing and sending the invoice, payments | invoice, current account, payment | invoicing integration |
| **Deviations** | Cancellation, return, loss, penalty, missing item | cancellation, return request, penalty, missing item | marketplace, customer, carrier, supplier |

### Those that pass the test comfortably

**Production and sourcing** speaks its own vocabulary and that vocabulary occurs in no other cluster.
It knows no sales channel; it is not affected at all if the number of channels grows. It sits
one-to-one on flow 6 but has a rationale: that flow was split from the right place in the first place.

**Supplier catalog** is also on its own. The XML world has no standard, no notification, its identity
is supplier-specific; its structure does not change even if the number of suppliers rises to dozens.

**Shipment** is solid, because most of its events are produced not by us but by the shipping provider
and the carrier. When the greater part of the decision is outside, that work can be said to stand on
its own.

**Stock** also passes the test but for a different reason: all eleven of its events are produced by
the company and none is recorded. Because nothing comes from outside, there is also no source to
correct it. Because the word finding shows no divergence, it is not split, it stands as a single
cluster.

### Those that show cracks

**Catalog** does not speak a single language. On the marketplace the category is selected from a ready
tree and a mandatory attribute list comes; on the site the company owns the tree and there is no such
constraint. The variant behaves oppositely in the two as well — on the marketplace each variant is a
separate ad, on the site a single record. This cluster may want to split in two.

**Documents and money** is an incomplete cluster. The money side could not be dumped at all; we have
only the invoice in hand, the money flow's information is with other people at the company. In its
form today there is not enough material to test.

**Deviations** is the most disputed. Cancellation and return run in three separate ways across three
channels, and the money path in particular is entirely different: on the marketplace the marketplace
pays the customer directly, on the site the company pays, in dropshipping the supplier pays the
company and the company the customer. A single cluster, or each channel its own deviation side?

### What fails the channel test

**Order collection** works in its current form for the marketplace and the site, but the order of
sellers whose panel we cannot access finds no place within this cluster: that order does not come as
an order at all, it comes as a label. When a channel is added, the shape of the cluster breaks.

---

## 4 · Candidate subdomains

The last step is to name the clusters. A subdomain is a part the business itself divides — not one we
divide. Even if no software is ever built, that division stands there, because what separates it is
the change of the work done and of responsibility.

For this reason the list below is not a boundary list. Where the boundary will pass, which model will
be built and what will merge and what will separate is a design decision; it is made in the
`03-bounded-contexts/` step. Here only why each area stands on its own is written.

| Candidate subdomain | Why it stands on its own |
|---|---|
| **Production and sourcing** | All of its vocabulary is its own: semi-finished good, component, subcontracting, scrap, bill of materials. It knows no sales channel, it is not affected if the number of channels grows. |
| **Catalog** | The product's sellable description exists independently of where it is sold. But the category does not mean the same thing on the marketplace and the site; the area may want to split in two. |
| **The ad living on the marketplace** | Almost all the decisions are made by the marketplace. The status sets and what is editable are the thing that diverges most among the marketplaces. |
| **Supplier catalog** | No standard, no notification, identity supplier-specific. "Product" here is not a thing on hand but a row. |
| **Order collection** | The business unit is `(seller × marketplace)`. The number of accounts to walk through grows not with sales volume but with the number of sellers; this is the thing no counterpart could be found for on the market. |
| **Package** | It has its own rules around the cargo code. Splitting, breaking down and label invalidity carry meaning only here. |
| **Shipment** | Most of the events are produced by external parties; the company sends requests and makes selections. |
| **Dropship procurement** | In return for the order a second order is given to the supplier and the cargo code there ceases to be an identity and turns into an instruction. The return risk is also born here and stays with the company. |
| **Stock** | All eleven events are produced by the company and none is recorded. Only one of five separate kinds has a written number, and that too derives from the unwritten ones. |
| **Parties and identity** | There are four roles, the same person can carry several at once and they are separated in no record. The only record place is outside the company. |
| **Documents and money** | The only written form of the sale outside the company is born here. The money side could not yet be dumped; the area is incomplete in its current form. |
| **Deviations** | The reverse flow runs with its own language. But there are three separate money paths per channel; whether the area is single is uncertain. |

### The three places that will be most disputed in the next step

These are not candidate subdomains but observations. But it is possible to say already that when the
boundary discussion begins, these are where it will return to most.

**The cargo code is a joint.** Everything below binds to it and four separate parties produce it.
Moreover the moment it is born shifts by marketplace, so it does not sit in a fixed place.

**Stock is both the most shared and the most ownerless area.** All four sales channels deduct from it,
none owns it, and all its events are produced in the company's own hands.

**The invoicing integration carries three separate responsibilities at once.** The party record, the
wholesale order's only written form and the goods receipt's only trace — all three sit in that
external application.

---

## Next step

This document's output, the candidate subdomain list, becomes the input of the classification:
`02-subdomain-classification/`. There the question asked changes — no longer "into which subdomains
does the business split" but "which subdomain sets the company apart from its competitors, which is
merely necessary, which can be bought ready-made."

The core hypothesis in the vision's §6 will also be tested there: multi-seller marketplace operation,
multi-channel single stock pool, category and attribute mapping, cost-based pricing. The vision wrote
these explicitly as a hypothesis; when overlaid with the candidate list in this document, which one is
genuinely distinguishing will be seen.
