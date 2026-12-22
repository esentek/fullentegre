# Flow 3 — Wholesale sale

The company selling products directly to parties other than the end customer. It does not go through
a marketplace or the site; the business runs by talking on the phone, and the other party buys with
an invoice.

---

## A · Who the wholesale customer is

A wholesale customer is not a sales channel but a kind of relationship. **Anyone other than the end
customer who sources a product from the company can be a wholesale customer**, even if the same party
is already doing business under another capacity.

| Event | Who | Frequency |
|---|---|---|
| A customer wanting wholesale product called by phone | customer | rarely |
| A seller whose panel we access requested wholesale product | seller | rarely |
| A seller who sends barcodes requested wholesale product | seller | rarely |

A wholesale customer arises in three separate ways:

- **Coming from outside.** Finds the company from the website, calls by phone. Whether it is by
  phone, WhatsApp or face to face makes no difference.
- **A seller whose panel we access.** Even though we ship from their panel, they want the product in
  their own hands. Example: the company does not work on Saturdays, the seller wants to ship that day
  too.
- **A seller who sends barcodes.** If a product keeps going out, instead of sending a barcode each
  time they switch to buying the product from us wholesale and selling from their own stock.

So the same person can be a seller, a dropshipping customer and a wholesale customer at the same time.

## B · Taking the order

| Event | Who | Frequency |
|---|---|---|
| Wholesale order taken verbally | us | rarely |
| Price determined | us | rarely |
| Order not recorded anywhere separate | us | rarely |

There is no fixed wholesale price list. The price is given at that moment according to the customer
and the quantity; the decision is entirely the company's.

No separate record is kept for the order itself. What was asked for and what price was given stay
only in the conversation at the time of the order; the written form comes when the invoice is issued,
as invoice lines.

## C · Current account and invoice

| Event | Who | Frequency |
|---|---|---|
| Current-account information requested from the customer | us | rarely |
| Current account recorded in the invoicing integration | us | rarely |
| Order lines written into the invoice | us | rarely |
| Invoice issued | invoicing integration | rarely |
| Current account tracked | boss | rarely |

The wholesale sale's record goes through the invoice. The customer's current-account information is
taken and recorded in the same invoicing integration (Bizim Hesap) as the marketplaces and the site,
and the invoice is issued from there.

This applies to everyone regardless of who bought under which capacity: the seller whose panel we
access, the seller who sends barcodes, and the wholesaler coming from outside are all invoiced from
the same place.

The current account is tracked by the boss, again through the invoicing integration.

## D · Delivery

| Event | Who | Frequency |
|---|---|---|
| Customer came and took the product | customer | rarely |
| Product taken and dropped off by the company vehicle | us | rarely |
| Customer requested shipping | customer | rarely |
| Shipment created at the shipping provider | us | rarely |
| Product and desi information entered at the shipping provider | us | rarely |
| Shipping label created | shipping provider | rarely |
| Label printed | us | rarely |
| Label stuck on the package | us | rarely |
| Package handed to the carrier | us | rarely |

All three ways are used; which one is chosen varies by situation.

When the customer requests shipping, the shipment is created from the shipping provider — the same
way as in flow 2. Product and desi information is entered, the carrier is chosen from among the prices
that come back, and the fee is deducted from the topped-up balance. The label is printed and stuck on
the package, and the package is handed to the carrier. The company has no separate agreement with any
carrier.

## E · Stock

| Event | Who | Frequency |
|---|---|---|
| Shelves counted | us | rarely |
| Quantity on hand found | us | rarely |
| Marketplace stock updated by hand | us | rarely |
| Site stock updated by hand | us | rarely |
| The sold product's stock outflow was written nowhere | us | rarely |

In wholesale sales, stock is not deducted automatically. After the product goes out, the shelves are
gone to and the quantity on hand is counted, then the number found is entered by hand into all
marketplaces and the site one by one. The product that went out itself is written nowhere; what is
written is the new quantity resulting from the count.

How stock behaves for component-based products and subcontracted semi-finished goods is not the
subject of this flow; it will be handled in the stock change flow.

---

## Hot spots

1. **The order's only record is the invoice, and that too is external.** Between the order moment and
   the invoice moment, the order has no written form. When it does become written, it sits not in the
   company's own system but inside the invoicing integration. To see what was asked for, what price
   was given and who it was sold to, you have to look there.

2. **The price is re-decided on each sale.** There is no fixed list; the price is given at that moment
   according to the customer and the quantity. What price was previously given to the same customer
   can be found only by looking at old invoice lines.

3. **Stock is corrected by counting.** The sale does not deduct stock; after the product goes out the
   shelf is counted and the result is written by hand to all channels. Throughout the time between
   the count and the writing, the number on every channel is wrong.

4. **The same party in several capacities.** A person can be a seller, a dropshipping customer and a
   wholesale customer at the same time. Today these capacities are not separated in any record; how
   much someone bought of which kind of business is not visible in a single place.

## Terms

| Term | Meaning |
|---|---|
| Wholesale customer | A party other than the end customer that sources product from the company; not a channel, a kind of relationship |
| Current account | The record opened in the invoicing integration for a party (customer or supplier); its debt and credit are held here |
| Count | Counting the product on the shelves by hand and finding the quantity on hand |

## Open questions

Most of the open questions in this flow are not unknown, but **not yet formed.** Wholesale sales is a
verbal, low-volume business today. The answers to the questions below will emerge on their own as the
operation grows; they do not need to be decided now.

- How often does a wholesale order come? Once a day, a few times a month?
- Is payment up front or on term? If there is a term, how is its duration determined?
- How is collection done, and what happens to an unpaid invoice?
- Are there returns in wholesale sales? If so, how do they run?
- Is there a minimum order quantity?
- Is any record kept of the delivery made by the company vehicle?
- Where is the price previously given to the same customer remembered from?
