# Foundational documents and decision records

- **Date:** 2026-11-29
- **Screen:** —
- **OpenSpec change:** —

## What was requested

Putting the architecture on paper before starting to write code. The same work
had earlier been written without a plan and had become unmaintainable; this time
every decision should be written down together with its rationale, and the code
should be made to obey those decisions.

Also, since the project will live on GitHub, someone looking in from the outside
should be able to read what was done and why it was done that way.

## What was done

- The repository was set up, `.gitignore` was written, and no file containing
  credentials entered tracking.
- `CLAUDE.md` was written: the layer rules, the file-header format, the language
  rule, the library rule, the document discipline.
- **37 architecture decision records** were written. Each is in the structure
  context → decision → why not the others → consequences; the cost of each
  decision and the part left to the code were written separately.
- OpenSpec was set up and the project context entered `openspec/config.yaml`.
- The documents were brought under one roof: `domain-design/` and
  `architecture/` are now inside `docs/`. The decision records were split by
  language as `adr/tr/` and `adr/en/`; the Turkish version is the source of
  truth.
- The English names of the ten bounded contexts were fixed in a single source.
  Three contradictions between document and decision record were resolved:
  `Inventory`, `Dropshipping`, `Business Partners`.
- `docs/README.md` was written: what the application does, the ten contexts, the
  architecture, the topic headings of the decisions taken, the repository map.
- This folder and the `development-stage` skill that writes it were set up.

## Context and code

| | |
|---|---|
| Context | the boundaries and English names of the ten contexts were fixed |
| Schema and tables | the schema names were decided, no table was written |
| Mechanism | determined as a decision, no code was written |

No code was written at this stage. The output is documents.

## Applied decisions

The output of this stage is the decisions themselves. All of them are under
[`architecture/adr/tr/`](../../../02-architecture/adr/en/README.md). The ones
that directly bind the later stages:

- [ADR-0001](../../../02-architecture/adr/en/0001-adr-sablonu.md) — decision
  record format; from now on every decision is written with this template
- [ADR-0004](../../../02-architecture/adr/en/0004-modul-siniri.md) — project tree
  and module boundary; the first code is written according to this layout
- [ADR-0036](../../../02-architecture/adr/en/0036-guvenlik-tabani.md) — 28
  security rules; the most critical is record ownership
- [ADR-0037](../../../02-architecture/adr/en/0037-kod-ve-belge-dili.md) —
  everything that goes into code is English, everything that explains the code is
  Turkish

## What's next

Infrastructure setup: the `cmd/`, `pkg/`, `modules/` layout, the import test that
enforces the layer rule, Docker and CI steps.
→ [02-infrastructure-setup.md](02-infrastructure-setup.md)
