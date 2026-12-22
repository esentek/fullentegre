# 04 · Context map

> Last updated: 6 December 2026

The previous document, the [bounded contexts](../03-bounded-contexts/03-bounded-contexts.md), said
where the nine boundaries pass. But knowing the boundaries is not enough: the nine contexts do not work
unaware of one another, data passes between them constantly. This document draws those transitions.

The question asked is this: **which context gives what to which, and when this relationship breaks, who
has to conform to whom.**

---

## 1 · What a context map is

A context map is the map showing the relationships between the bounded contexts. For each link it says
three things: which direction the data flows, which of the two sides can force the other to change, and
in what form the contact between them is established.

The moment the map is useful is the moment something changes. When a context changes, it says in advance
who will be affected, who can impose their word on whom, and where defense is needed. By the time code
starts being written, these decisions are already made.

---

## 2 · Direction: upstream and downstream

Every link has a direction. The **upstream** side is the one that produces the data or the model, the
**downstream** side is the one that consumes it. The measure is simple: if the downstream also has to
change when the upstream changes, the direction has been drawn correctly.

Our most obvious example is `Catalog` and `Listing`. If the name of a product in the catalog changes,
the ad on the channel has to change too; the reverse is not true, the ad being rejected on the
marketplace does not affect the catalog record. So `Catalog` is upstream, `Listing` downstream.

---

## 3 · The map

The end the arrow leaves is upstream, the end it enters is downstream; the letters `U` and `D` say this
again at the two ends of the arrow. The box on the arrow gives the type of the relationship; the types
are explained one by one in the next section.

<img src="harita.svg" alt="Nine bounded contexts and the fourteen links between them; each link with its upstream and downstream ends and the type of the relationship" width="100%">

In the top left of the map stands `Identity` and a single arrow leaves it, because it gives the same
thing to all nine contexts; drawing a separate arrow to each would make the map unreadable.

---

## 4 · Relationship types

### Customer–Supplier

A relationship in which the upstream side takes the downstream's needs into account. The downstream
makes requests, the upstream decides; but the upstream is obliged not to break the downstream.

<img src="iliski-cs.svg" alt="Catalog upstream, Listing downstream, relationship Customer–Supplier" width="520">

If the name or image in the catalog changes, the ad has to change too, but `Catalog` is obliged to give
this change in a form that will not break `Listing`'s ad.

### Partnership

A relationship in which the two contexts are mutually dependent, in which one cannot work correctly on
its own. Not a one-way "I ask, you give" relationship; the two sides are planned together and change
together.

<img src="iliski-p.svg" alt="A two-way Partnership relationship between Order and Catalog" width="520">

The order deducts stock, and when the stock is not enough the order is cancelled; the two must be
correct at the same time, otherwise a good not on hand ends up sold.

### Open Host Service and Published Language

If a context serves many consumers, instead of making a separate agreement with each it publishes a
single **open service**; the common language that service speaks is called a **published language**.
Everyone enters through the same door, with the same words.

<img src="iliski-ohs.svg" alt="Identity upstream, all nine contexts downstream, relationship Open Host Service and Published Language" width="520">

Besides `Identity`, `Account connections` and `Business Partners` are also in the same position: all
three do not change shape according to their consumer, they publish a single interface.

### Conformist

A relationship in which the downstream side accepts the upstream's model as is. It does not try to
translate, and cannot bargain either; whatever the upstream says, it uses that.

<img src="iliski-cf.svg" alt="The marketplace's label template upstream, Shipping downstream, relationship Conformist" width="520">

Some marketplaces make their own label template mandatory and we print that template as is; because
there is nothing to translate there is no point in placing a layer in between.

### Anti-Corruption Layer

A translation layer that prevents a foreign model from bringing its own words inside. Not a separate
context but a layer standing at the edge of the downstream context: the domain defines a **port**, an
**adapter** for each external system implements that port, and the translation happens inside the
adapter.

<img src="iliski-acl.svg" alt="The marketplace API upstream, Listing downstream, an anti-corruption layer in between" width="520">

One marketplace calls the same thing `listingId`, another `productCode`; if we take it inside without
translating, the words of four marketplaces begin to live inside our model at once.

### The two types we do not use

**Shared Kernel** is two contexts sharing a common model part; because each change binds both sides it
weakens the boundary. We do not have it and deliberately do not — `Order` and `Catalog` pass messages to
each other instead of sharing a common table.

**Separate Ways** is two contexts not talking at all. There is no completely disconnected pair on the
map; even `Identity`, standing at the very edge, touches all of them.

---

## 5 · Contact with external systems

All nine contexts are ours. The marketplace, the website, the shipping provider, the invoicing
integration and the supplier are not ours: we do not build their models, they announce changes to us
without asking. This is the map's real line of defense.

<img src="harita-dis-temas.svg" alt="Five external systems and the five contexts facing them; an anti-corruption layer at each contact" width="100%">

Five contexts face outward and each has its own ACL: `Listing`, `Order`, `Shipping`, `Invoicing`,
`Dropshipping`. In the four that face inward — `Catalog`, `Business Partners`, `Account connections`,
`Identity` — there is no ACL, because they have no contact with the outside world at all.

The reason the boxes stand not in the middle of the arrow but right at the context's edge is this: the
translation layer is not an agreement standing between the two sides, but a defense we place at our own
edge. The marketplace does not even know of it.

`Shipping` having two separate external contacts is not a flaw but the reality of the business — the
dump's finding says the same thing: *cargo goes out two separate ways, the marketplace's own agreement
and the intermediary shipping provider.* Their label, tracking number and status words differ; both are
translated into our single word `shipment`.

---

## 6 · The full list of links

| Upstream | Downstream | Type | What flows |
|---|---|---|---|
| Identity | all nine contexts | `OHS / PL` | who logged in, what they are authorized for |
| Account connections | Listing, Order, Shipping | `OHS` | which seller, which channel, which access |
| Business Partners | Order, Invoicing | `OHS` | customer, supplier, current-account definition |
| Catalog | Listing | `C/S` | the item record the ad rests on and the quantity to be written to the channel |
| Listing | Order | `C/S` | which ad the line in the incoming order belongs to |
| Order | Catalog | `P` | the sale deducts stock, cancellation adds it back; if there is no stock the order is cancelled |
| Order | Shipping | `C/S` | the package to be shipped |
| Order | Invoicing | `C/S` | the lines to be invoiced |
| Order | Dropshipping | `C/S` | the order to be passed to the supplier |
| Shipping | Dropshipping | `C/S` | the cargo code to be given to the supplier |
| Dropshipping | Catalog | `C/S` | the item record of the product coming from the XML |
| Dropshipping | Listing | `C/S` | the price and quantity coming from the supplier |

Abbreviations: `C/S` Customer–Supplier · `P` Partnership · `OHS` Open Host Service ·
`PL` Published Language · `ACL` Anti-Corruption Layer · `CF` Conformist.

---

## Next step

The map says that the same word has to be translated as it crosses between two contexts. So what is the
**single definition** of those words within each boundary?

[`05-glossary/`](../05-glossary/05-glossary.md) will write this. The queued entries came out of these
two steps: the three separate meanings of `product`, the distinction between `listing` and `ad`,
`party` and `role`, `shipment` and `package`, and the word `dropshipping` being used in two opposite
roles.
