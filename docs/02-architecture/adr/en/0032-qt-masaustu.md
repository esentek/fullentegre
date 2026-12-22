# ADR-0032 — Qt desktop client

- **Status:** Accepted
- **Date:** 2026-11-29
- **Decision-maker:** Software developer
- **Related:** [ADR-0033](0033-react-web.md), [ADR-0034](0034-flutter-mobil.md), [ADR-0035](0035-api-sozlesmesi.md)

## Context

The primary place the application is used is the office computer. It stays open
all day, orders are processed from it, the barcode reader is connected to it, the
shipping label is printed from it.

There are three access levels (defined in the business model) and the desktop
uses the most privileged one.

## Decision

The desktop client is written in Qt. It talks to the backend over HTTP, via the
`/api/v1` contract ([ADR-0035](0035-api-sozlesmesi.md)).

The client **holds no state**; all data is read from the backend. There is no
local database copy.

The session token is stored in the operating system's credential vault (Windows
Credential Manager) ([ADR-0036](0036-guvenlik-tabani.md), rule 21).

## Why not the alternatives

### Electron or Tauri (desktop with web technologies)

The React interface ([ADR-0033](0033-react-web.md)) could have been used on the
desktop too; one interface code base, one maintenance.

The reason for rejection is hardware access. We need to talk to devices such as
the barcode reader, the label printer and the scale; these are work at the serial
port and printer driver level. In Electron this means writing a native module,
which ultimately drops back down into C++ code anyway.

A second reason: Electron carries a Chromium in every installation. For an
application that stays open all day on the office computer, the memory
consumption makes a difference.

Tauri is lighter (it uses the system web view) but the same problem remains on
the hardware side.

### Only a web interface instead of a desktop

A single interface, the least work. Barcode reader and printer access from the
browser is limited; the print operation goes through the browser dialog and
causes alignment problems on the label printer.

### WinUI, WPF or .NET MAUI

The most natural choices on Windows. The reason for rejection: lock-in to
Windows. Qt also running on Linux with the same code means that if a customer
later wants a different operating system, no rewrite is required.

### Desktop with Go (Fyne, Walk)

Since the backend is Go, it would have been a single language. The reason for
rejection is maturity: for complex interface components such as tables, trees and
context menus, the Go libraries are not at Qt's level. The main screen of this
application is an order table with thousands of rows.

## Consequences

**Upside**

- Hardware access is direct; no intermediate layer.
- A single-file distribution is possible.
- Cross-platform; no lock-in to Windows.

**Cost**

- A third interface technology. Together with React and Flutter, three separate
  interface code bases are maintained.
- C++ development speed is below that of the web interface.
- An interface change is repeated in three places. The API contract
  ([ADR-0035](0035-api-sozlesmesi.md)) is important for this reason: at least the
  data contract is read from a single place.
