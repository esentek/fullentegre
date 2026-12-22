# ADR-0033 — React web interface

- **Status:** Accepted
- **Date:** 2026-11-29
- **Decision-maker:** Software developer
- **Related:** [ADR-0032](0032-qt-masaustu.md), [ADR-0035](0035-api-sozlesmesi.md), [ADR-0036](0036-guvenlik-tabani.md)

## Context

The desktop client ([ADR-0032](0032-qt-masaustu.md)) is on the office computer.
But some places of use do not fit the desktop:

```
warehouse staff   only the packing screen, from their own computer
accounting        only the invoice screen, from their own computer
off-site access   looking from a browser without doing an installation
```

Two of the three access levels work this way. Instead of installing and updating
the Qt application on every machine, access from the browser is needed.

## Decision

The web interface is written in React. It talks to the backend over the `/api/v1`
contract ([ADR-0035](0035-api-sozlesmesi.md)).

Security rules ([ADR-0036](0036-guvenlik-tabani.md)):

```
17  dangerouslySetInnerHTML FORBIDDEN — React's own escaping is used (XSS)
18  the token is NOT in localStorage; httpOnly cookie or in memory
19  if a cookie is used, SameSite=Strict + CSRF token
20  no secret goes into the frontend bundle
```

Rule 20 is especially important: everything that goes to the browser is visible.
The marketplace API key never reaches the client under any circumstance; the side
that makes the request to the marketplace is always the backend.

## Why not the alternatives

### Vue or Svelte

Svelte produces a smaller bundle, Vue has a gentler learning curve. Both are
technically suitable.

React's two reasons for being chosen: it is the interface library most in demand
in job interviews, and, apart from Flutter, it has the widest third-party
component ecosystem. This project needs tables, filters and column settings with
thousands of rows; ready-made table components are more mature on the React side.

### Server-side HTML templating (Go `html/template`)

The backend produces HTML, with almost no JavaScript. The fewest moving parts, a
single language, a single distribution.

The reason for rejection: the order screen has to update live — a new order
arrives every 10 seconds ([ADR-0023](0023-senkronizasyon.md)) and refreshing the
page pulls the user out of their work. Table sorting, multi-selection and bulk
operations also mean a page refresh on every click with a server template.

### HTMX

Server templating combined with live updates. It solves most of the problems
above and almost eliminates writing JavaScript. A real option.

The reason for rejection: on screens that hold complex client-side state, such as
the bulk product upload screen, HTMX's model is strained. Also, the job-interview
goal (the project's purpose in the context of [ADR-0001](0001-adr-sablonu.md))
pushes React forward.

### Porting the Qt interface to the web (Qt for WebAssembly)

A single interface code base. The bundle size is very large, the initial load
time in the browser is unacceptable, and accessibility and browser behaviors
(back button, link copying) do not work.

## Consequences

**Upside**

- Requires no installation; a browser is enough.
- Warehouse and accounting staff see only their own screen.
- Updates are in a single place; no distribution to each machine.

**Cost**

- Visual and behavioral consistency with the desktop interface is maintained by
  hand; two separate code bases.
- No hardware access (barcode reader, label printer). These screens are only on
  the desktop.
- JavaScript bundle size and the build step; the `npm` dependency tree is large
  on the Go side.
