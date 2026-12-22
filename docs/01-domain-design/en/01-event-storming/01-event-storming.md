# 01 · Big Picture Event Storming

> Last updated: 23 November 2026

This folder holds the whole of the big picture event storming: the event dump of the business as it
stands today, the merging of those events onto a single timeline, and the extraction of candidate
boundaries from event clusters. The dump describes the business in its form without software, run
through the marketplace panels and by hand.

> [!IMPORTANT]
> The files under `01-flows/` are end-to-end business flows, not bounded contexts. A file name is
> not a boundary name: the existence of a file called `01-marketplace-sale.md` does not mean there
> will be a context called "Marketplace Sale". The rationale is below, under *The flow and the
> boundary are not on the same axis*.

## Structure

```
01-event-storming/
├── 01-event-storming.md               this file — method and phase map
├── 01-flows/                          phase 1 · chaotic dump
├── 02-timeline/                       phase 2 · single surface
└── 03-clusters-and-pivotal-events/    phase 3 · candidate boundaries
```

The numbers show reading order and carry no other meaning. No gap is left, no place is held; a
folder whose turn has not come is not opened ahead of time.

## Flows

The list is not closed; a flow is added as the business is learned.

| # | Flow | Status |
|---|---|---|
| 1 | [Marketplace sale](01-flows/01-marketplace-sale.md) | Dumped |
| 2 | [Website sale](01-flows/02-website-sale.md) | Dumped |
| 3 | [Wholesale sale](01-flows/03-wholesale-sale.md) | Dumped |
| 4 | [Retail sale](01-flows/04-retail-sale.md) | Dumped |
| 5 | [Listing one's own product to the sales channels](01-flows/05-listing-products-to-marketplaces.md) | Dumped |
| 6 | [Stock change — component-based product, subcontracting, resale](01-flows/06-stock-change.md) | Dumped |
| 7 | [Dropshipping](01-flows/07-dropshipping.md) | Dumped |
| 8 | [Customer and supplier registration](01-flows/08-customer-and-supplier-registration.md) | Dumped |
| 9 | [Customer recognition](01-flows/09-customer-recognition.md) | Dumped |
| 10 | Invoice | Not handled for now |

## How this dump was gathered

Event storming is normally done in a room, with post-its stuck to a wall. When done remotely, a
shared online board is used; for this work Miro (with ready EventStorming templates), Mural
(facilitator controls and voting) and FigJam are the most preferred. In both cases the surface is
single, the participants look at the same surface at the same time.

Here there is neither a room nor a board. The dump was gathered through a two-person question and
answer: the person who personally runs the business told it, the other side repeated back what they
heard and marked the missing and contradictory places. Markdown files take the place of the
surface, table rows take the place of the post-it.

The known shortcoming of this method is that not everything can be seen at once. Phase 2 exists to
remedy this shortcoming.

## Why it was split into flows

Because the dump was gathered by talking, it had to be split. The split has two practical benefits:
not missing scope, and keeping each session manageable. Hundreds of events dumped into a single file
would be neither readable nor reviewable.

The split is not a modeling decision. The flow files are where the notes — to be moved onto a single
surface in the next phase — sit temporarily.

## The flow and the boundary are not on the same axis

A flow advances through time: what happened, then what happened. A bounded context, on the other
hand, is separated along language and responsibility: which word means what where, who makes the
decision. These two axes do not cut each other, they cross. A flow can pass through several
boundaries, a boundary can serve several flows.

The most visible sign of this is recurring events. Events like `stock deducted`, `cargo code
created`, `invoice issued` will come up in more than one flow. The same event appearing in many
flows shows that the event belongs not to a single flow but to a common boundary. For this reason
the repetition among flows is not cleaned up, it is left as the input of phase 3.

A check item for phase 3: if a context sits exactly one-to-one on a single flow, a rationale is
sought, it is not accepted as is. Otherwise what has been found is not a boundary but the very split
made at the start.

## Three phases

| Phase | What is done | Where | Status |
|---|---|---|---|
| **1 · Chaotic dump** | Events are dumped flow by flow, in past tense | `01-flows/` | Done |
| **2 · Timeline** | All flows' events are moved onto a single surface, repetitions are matched, gaps appear | [`02-timeline/`](02-timeline/02-timeline.md) | Written |
| **3 · Clustering** | Event clusters and pivotal events emerge, candidate boundaries appear | [`03-clusters-and-pivotal-events/`](03-clusters-and-pivotal-events/03-clusters-and-pivotal-events.md) | Written |

Phase 2 is not a new dump: it is the arrangement by time of the events gathered flow by flow in
phase 1. For this reason, once phase 2 is entered, tinkering with the flow files is not advised —
the material to be arranged comes from there.

But once the events enter chronological order, things missed while preparing the flows become
visible: an event left out between two phases, a single piece of work written under different names
in two flows, or a redundant row already sitting inside another event. When these are noticed, they
are corrected; phase 2 is for this reason also an audit step.

**A correction does not stay in one place.** Every addition, removal and rename made on the timeline
is also applied to the flow files. The two documents describe the same event cluster; one arranges
it by flow, the other by time. The moment a difference arises between them, both become unreliable.

Phase 3's output becomes the input of the next document:
[subdomain classification](../02-subdomain-classification/02-subdomain-classification.md).

## What an event is and is not

An event is something that has finished happening in the business and is written in the past tense.
The name of an operation, a screen name or a data name does not count as an event:

| Event | Not an event | Because |
|---|---|---|
| `shipping label printed` | `label printing` | The name of an operation, not something finished |
| `order cancelled` | `order management` | A screen name |
| `package received` | `order list` | A data name |

Events are dumped unordered. The heading groups in the flow files are to ease reading, not a
timeline.

A piece of work done by hand today does not drop off the list even if it will be done by FullEntegre
tomorrow. The event stays the same, only the party that produces it changes.

Uncertain or risky places are gathered under the **Hot spots** heading at the end of each flow file.
No solution ideas are written anywhere: this folder describes the business as it stands today; what
to do is decided at the design and spec stage.

## The event table and who produced the event

Each event table in the flow files has three columns:

| Event | Who | Frequency |
|---|---|---|
| Order created on the marketplace | marketplace | very often |
| Order seen | us | very often |
| Shipping labels printed | us | very often |
| Package delivered to the customer | carrier | very often |
| Customer created a return request | customer | rarely |

| Column | What it holds |
|---|---|
| **Event** | A single thing that has finished happening, in past tense. Actor, place and condition are not written here. |
| **Who** | The party that produced the event. A closed list: `us`, `customer`, `marketplace`, `site`, `carrier`, `shipping provider`, `invoicing integration`, `seller`, `supplier`, `subcontractor`, `boss`. |
| **Frequency** | `very often` or `rarely`. Shows whether the event happens every day or now and then. |

The timeline has no `Frequency` column; there the event's place is given in sequence, not by
repetition count. The other two columns are the same in both documents.

In the `Who` column, every row other than `us` describes an event not under the company's control.
This distinction will be useful in phase 3: the density of events coming from outside is often the
sign of a boundary.

## Marketplace names do not appear in event rows

Each marketplace behaves differently: one asks for order approval, another does not; on one the
cargo code is born as soon as the order drops, on another once the package is prepared. These
differences are not a rule but a variation.

FullEntegre will not accept a single marketplace's model as canon. For this reason event rows do not
contain a marketplace name, they are written as "some marketplaces". Behavioral differences are
gathered under each flow's **Variations** heading; where needed, a marketplace name may be cited as
an example in the explanatory text.

## Source and reliability

The dump rests on what the person who personally runs the business told. No event is added by
assumption; behind every row is a sentence that was said.

What is told is observation, not specification. Unknown places are not made up, they are written
under each flow file's **Open questions** heading. The documents live: as the business is learned, an
event is added, an open question is closed, a misunderstood row is corrected.
