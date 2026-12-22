# ADR-0002 — Modular monolith

- **Status:** Accepted
- **Date:** 2026-11-29
- **Decision-maker:** Software developer
- **Changed clause:** The context count is **nine**, not ten →
  [ADR-0041](0041-katalog-kalem-modeli.md). `Stock` is not a separate context;
  it is inside `Catalog`. Its name still appears in the list below; the body is
  not corrected. **This ADR's decision — single binary, modular monolith, no
  microservices — remains in force.**
- **Related:** [ADR-0004](0004-modul-siniri.md), [ADR-0012](0012-gateway.md), [ADR-0016](0016-veritabani.md), [ADR-0041](0041-katalog-kalem-modeli.md)

## Context

The application contains ten bounded contexts: Account connections, Catalog,
Listing, Order, Stock, Shipping, Dropship sourcing, Business partners,
Invoicing, Identity.

The runtime environment is as follows:

```
  One computer in the office is set aside as a server.
  The application and the database run on that machine.

  Other computers and phones in the office connect to it:
     warehouse computer · accounting computer · the owner's phone

  The number of users connected at once is in the tens.
  Not thousands or hundreds of thousands.
```

Each installation belongs to **a single company**. That is, when the
application is installed at a company it holds only that company's data; the
data of two companies does not sit side by side in the same installation. A
separate installation is made for each new customer.

These three things — one machine, tens of users, one company — draw the limits
of the decision.

The question: will these ten contexts be separate services, or modules inside a
single application.

## Decision

Single binary, single database, modular monolith. The ten contexts live as
modules inside one application. The module boundary is enforced in two places:
in the code by the import test ([ADR-0004](0004-modul-siniri.md)), and in the
database by schema separation ([ADR-0016](0016-veritabani.md)).

Synchronous communication between modules runs through the gateway
([ADR-0012](0012-gateway.md)); asynchronous communication runs through the
outbox ([ADR-0014](0014-outbox.md)). No module reads another module's table.

## Why not the alternatives

### Microservices

Running ten separate processes on a single office computer brings no gain and
much cost: calls over the network, distributed transactions, ten separate
deployments, service discovery, message queue infrastructure. This project has
no scale problem; the problem microservices solve does not exist here.

Microservices would have one real benefit in this project: enforcing the module
boundary physically. The modular monolith achieves the same effect far more
cheaply with the import test.

### Layered monolith, with no module separation

There are layers but no module separation: all contexts are in the same package
tree and share the same tables.

The problem: it stays unclear which code is responsible for which data. When two
separate flows write to the same table, it is not known which one the rule lives
in, and when one context's data is read by another context's query, the
dependency becomes invisible. The module boundary removes this ambiguity.

## Consequences

**The good**

- Single deployment, single log, single database backup.
- Calls between modules are checked at compile time; there is no such error
  class as a network failure.
- If a module later wants to move to a separate process, the boundary is already
  drawn.

**The cost**

- The language does not enforce the boundary. Without the import test the
  modules would blend into each other over time.
- Because it is a single process, one module panicking can bring down the whole
  application. The outbox worker and the pollers are therefore wrapped with
  `recover`.

**Left to the code**

- If a module moves to a separate process, that boundary will need an inbox; the
  trigger is recorded in [ADR-0019](0019-idempotency.md).
