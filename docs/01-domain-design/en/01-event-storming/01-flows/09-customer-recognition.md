# Flow 9 — Customer recognition

Trying to tell whether the customer placing an order has bought before.

This flow is short and runs by eye today. Customer history sits in a single place — the invoicing
integration — but there are only customers coming from the business owner's own marketplaces there.
The customers of the other sellers whose panel we access are not registered there at all. For this
reason the answer to the history question is most often found by searching through the panels.

---

## A · The information the marketplace gives

| Event | Who | Frequency |
|---|---|---|
| Some marketplaces showed the first-order information next to the order | marketplace | very often |
| The customer's history was looked at in the invoicing integration | us | rarely |

The customer's name is written next to the order. On only one of the marketplaces, if the customer is
buying for the first time on that marketplace, a "first order" note appears under their name
(Trendyol). On the other marketplaces there is no such information at all — it was not seen on N11 or
Pazarama.

This information was recently removed. That is, the only ready information the flow relied on is no
longer there.

Even when it was shown, its scope was only that marketplace. It did not cover shopping done from
another marketplace or from another seller's account.

Apart from this there is one source: the invoicing integration. Because customer information drops
there as orders come, history accumulates there and it is sometimes looked at. But only the business
owner's own marketplaces are connected to this service; the customers of the other sellers whose
panel we access are not registered there at all.

## B · Searching by hand

| Event | Who | Frequency |
|---|---|---|
| The customer's name felt familiar | us | rarely |
| A search by customer name was done on the panel | us | rarely |
| The same search was repeated on the other sellers' panels | us | rarely |
| It was seen that the customer had bought before | us | rarely |
| It was decided that the customer was buying for the first time | us | rarely |
| It was seen that the customer had also bought from another marketplace | us | rarely |
| The customer's past orders viewed | us | rarely |

The search is not done on every order. It is done when the customer's name feels familiar.

The method is this: the name and surname are entered into the panel's customer search. That is the
only thing searched. If a result comes up the customer is counted as having bought before; if not,
they are counted as buying for the first time.

To tell whether a customer has ever bought from the company, this search is repeated across all the
marketplaces of all the sellers whose marketplace information is with the company. The number of
panels to look at goes from two up to eight.

There is no way to look at the customers of sellers whose marketplace information is not with the
company.

That the same customer has shopped from different marketplaces can be seen this way.

## C · Outcome

| Event | Who | Frequency |
|---|---|---|
| A gift was put in for a first-time customer | us | rarely |

If the customer is buying for the first time on that marketplace, a gift is put in the package. What
the gift will be and whether it is put in is not bound to a rule; it is decided according to the
preference at the time.

When it is understood that the customer has bought before, nothing is done. The information is learned
and stays there.

---

## Hot spots

1. **Customer history exists but half of it is missing.** History accumulates in the invoicing
   integration, but only the business owner's own marketplaces are connected there. The customers of
   the other sellers whose panel we access are not registered at all. So the only record place is
   both external and partial.

2. **The "first order" information comes from a single marketplace.** The others do not give this
   information at all; the one that gives it may also have removed it. So the source of the
   information is both single and uncertain.

3. **The first-customer decision can be wrong.** A customer buying for the first time on one
   marketplace may be an old customer on another. The gift decision is made with this incomplete
   information.

4. **The search depends on the eye and on remembering.** A customer whose name does not feel familiar
   is not searched at all; whether it feels familiar also depends on the person.

5. **Matching by name is not reliable and has given a wrong result.** The only thing searched is the
   name and surname. Two different customers carrying the same name have been confused.

6. **A separate panel is browsed for each seller.** The answer to a single customer question requires
   browsing up to eight panels.

7. **The customers of sellers whose marketplace information is not with the company do not appear at
   all.** Customer history is incomplete from the very start; there is no way to look at that part.

8. **The information found is of no use.** When it is understood that the customer has bought before,
   nothing is done. The only return for the effort spent is the gift decision.

## Terms

| Term | Meaning |
|---|---|
| First-order information | The note some marketplaces show next to the order indicating that the customer is buying for the first time on that marketplace |

## Open questions

- In which situations is the customer history in the invoicing integration looked at, and how much use is it?
- What happened because of the confused customer — did a wrong gift go out, or was there another consequence?
