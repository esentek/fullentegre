# ADR-0034 — Flutter mobile client

- **Status:** Accepted
- **Date:** 2026-11-29
- **Decision-maker:** Software developer
- **Related:** [ADR-0033](0033-react-web.md), [ADR-0035](0035-api-sozlesmesi.md)

## Context

The mobile need is different from desktop and web. Not a full management
interface, but two narrow jobs:

```
viewing        "how many orders came in today", "what is the stock of that product"
               a quick check while off-site

notification   new order, stock depletion, price drift
               ([ADR-0020](0020-urun-ve-ilan-gecmisi.md))
```

The mobile client has one important characteristic: **it cannot be force-updated.**
If the user does not update the app, the old version stays in their pocket and
keeps calling the old endpoints. This is the sole justification for the API
versioning decision ([ADR-0035](0035-api-sozlesmesi.md)).

## Decision

The mobile client is written in Flutter. It talks to the backend over the
`/api/v1` contract.

The scope is deliberately narrow: viewing and notification. Screens such as
product upload, bulk operations and price rule definition are not on mobile.

## Why not the alternatives

### React Native

React knowledge ([ADR-0033](0033-react-web.md)) could have been used directly;
one language, one ecosystem.

The reason for rejection: Flutter using a single drawing engine provides visual
consistency between iOS and Android on its own. Because React Native wraps
platform components, the same code looks different on the two platforms and the
differences are closed by hand. In a narrowly scoped application, dealing with
that difference is unwanted.

A second reason: Flutter is also a skill wanted in job interviews and opens up a
different area from React.

### Only a mobile-responsive web interface

The React interface ([ADR-0033](0033-react-web.md)) running on the phone too. No
new code is needed, and the versioning problem disappears too — the browser
always loads the latest version.

A single reason for rejection: **push notification.** Browser notifications are
limited on iOS and do not work reliably while the app is closed. Because
notification is half of the mobile need, this is decisive.

Note: if this justification weakens (if iOS browser notifications mature), the
decision is worth revisiting. The mobile client is a third code base and this is
the most debatable decision in the project.

### Native Android and iOS (Kotlin + Swift)

The best platform fit. Two separate code bases, two separate languages.
Disproportionate for a narrowly scoped application.

### Not writing a mobile client at all

Desktop and web would have been enough; the mobile scope is already narrow. The
justification for writing it was that the need for push notifications required it.

## Consequences

**Upside**

- A quick check from off-site and push notifications are possible.
- A single code base ships to two platforms.
- Because the scope is kept narrow, the maintenance burden is limited.

**Cost**

- A third interface code base, a third language (Dart).
- **API versioning becomes mandatory** ([ADR-0035](0035-api-sozlesmesi.md)). An
  old mobile version can keep calling old endpoints for months, so an endpoint
  cannot be changed in a breaking way.
- App store processes (review, releasing a version) bring extra work.
- Mobile connects from outside the office network; the backend needs a publicly
  accessible address. This widens the security surface
  ([ADR-0036](0036-guvenlik-tabani.md)).

**Left to the code**

- How the backend will be exposed externally (static IP, tunnel service, VPN).
  Because it has a security impact, it will be evaluated separately; the mobile
  client is last in the sequence.
