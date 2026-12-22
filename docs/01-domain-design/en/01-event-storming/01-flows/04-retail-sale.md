# Flow 4 — Retail sale

A sale made to a customer coming into the shop. This is the shortest flow of the four channels: there
is no system in between, and no order, record or status is formed.

---

## A · The sale

| Event | Who | Frequency |
|---|---|---|
| Customer came into the shop | customer | very often |
| Product selected from the display or the shelf | customer | very often |
| Price told verbally | us | very often |
| Paid in cash | customer | very often |
| Paid by card | customer | very often |
| Product given to the customer | us | very often |
| Sale not recorded anywhere | us | very often |

The products sit in the display and on the shelves. The customer selects, the price is told, payment
is made in cash or by card, the product is given. No order number, customer record, status or any
record is formed.

## B · Stock

| Event | Who | Frequency |
|---|---|---|
| The product on the shelf was noticed to be getting low | us | rarely |
| Marketplace stock updated by hand | us | rarely |
| Forgot to deduct stock | us | rarely |
| The sold product's stock outflow was written nowhere | us | very often |

The retail sale deducts no stock. When the product on the shelf is noticed getting low by eye, the
marketplaces are logged into and the number is reduced by hand, but this is not done every time.

---

## Hot spots

1. **The sale has no record at all.** This is the only one of the four sales channels with no record.
   What was sold, for how much, whether it was cash or card — none of it sits anywhere.

2. **Stock deduction depends on the eye and on remembering.** The deduction is done only when the
   shelf is noticed getting low, and not always. In the time that passes, the number on the
   marketplaces shows more than it really is.

This second item is directly connected to the other flows: it is one of the nearest causes of the
*order cancelled because stock was not on hand* event in flow 1. A product that went out from the
shop still appearing for sale on the marketplace turns into an order cancellation and a penalty risk
on the marketplace.

## Terms

No new term came up in this flow.

## Open questions

- Is there a cash register or receipt? How does the tax side run?
- Is the cash-and-card distinction kept somewhere?
- What happens if a customer who bought from the shop wants a return or exchange?
- Are all products sold in the shop also listed on the marketplaces? Is there any product sold only in the shop?
- Is the shelf getting low checked at a specific time, or noticed at random?
