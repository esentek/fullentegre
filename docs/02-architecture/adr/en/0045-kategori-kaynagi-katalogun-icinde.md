# ADR-0045 — The marketplace category tree is inside Catalog

- **Status:** Accepted
- **Date:** 2026-12-13
- **Decision-maker:** Software developer
- **Decision type:** architectural
- **Related:** [ADR-0044](0044-kategori-kaynagi.md), [ADR-0004](0004-modul-siniri.md), [ADR-0006](0006-port-yerlesimi.md), [ADR-0016](0016-veritabani.md), [ADR-0041](0041-katalog-kalem-modeli.md)

## Context

[ADR-0044](0044-kategori-kaynagi.md) made the category source two-sourced and, in
its clause 4, put the marketplace tree in a separate module tree named
`modules/category/` and a separate schema named `category.*`. After the code was
written, it was seen that that separation had no equivalent.

**The separation had no justification.** There are three legitimate reasons to
separate a module: separate deployment, separate scaling, separate team. None of
the three was present. The only customer of the category tree is Catalog; no other
context asks for a category.

**The separation also did not establish a context.** What determines a bounded
context is not where the data comes from, but its having its own language and its
own expert. The words "leaf category," "mapping" are Catalog's words about the
product. The tree coming from the marketplace is, in the language of Domain-Driven
Design, **external reference data**; the layer that translates it is an
**Anticorruption Layer**, that is, an adapter inside the consuming context.

**The separation imposed a cost.** Because of Go's `internal/` rule, `main.go`
could not name the service's types; for this reason a separate exposed type set
and a translation facade were written, and one more translation on Catalog's side.
The same data was translated three times and the only reason for the three
translations was the module boundary.

**The separation also went against the project rule.** `CLAUDE.md` says that the
category-matching logic stands inside the Catalog context, in the same code.

[ADR-0016](0016-veritabani.md) says the schema boundary follows the **module**
boundary and the same ADR carries the precedent of this: because stock is inside
Catalog, the `inventory` schema was never opened. If the code enters Catalog, the
`category.*` schema remaining would mean Catalog reading from a schema outside its
own.

## Decision

### 1 · The marketplace category tree lives inside the Catalog module

`modules/category/` closes. The tree, mapping and change ledger enter Catalog's
tree:

```
modules/catalog/internal/
  domain/
    source_category.go     marketplace category · path rules
    category_mapping.go    mapping · mapping view
    category_change.go     change types · tree diff
  application/
    port.go                three repository ports + marketplace client port
    command/sync_source_categories_handler.go
    command/import_category_mappings_handler.go
    query/list_category_tree_handler.go · search · changes
  infrastructure/
    postgres/              three repositories
    marketplace/           Trendyol category client
    seed/                  mapping CSV reader
```

The client going to the marketplace stands in Catalog's
`infrastructure/marketplace/` folder — the same as where the Order module keeps its
marketplace implementers in its own `infrastructure/marketplace/` folder.

### 2 · The tables move to the `catalog` schema, the `category` schema closes

`marketplace_categories`, `category_mappings` and `category_changes` are now in the
`catalog` schema. The tables are not merged, their columns do not change; only the
schema name changes. The move is done with a schema step and the existing data is
copied — the tree is not re-fetched, the ledger is not rebuilt.

**ADR-0044 §4's "separate schema" justification falls.** That justification was
portability; what provides portability is not the schema but the port below.

### 3 · The boundary is drawn by the REPOSITORY ports, not the service port

ADR-0044 §2 and §3 defined a single `CategorySource` port and its two implementers
(local/remote). That port is removed. In its place come three repository ports:
`SourceCategoryRepository`, `CategoryMappingRepository`,
`CategoryChangeRepository` — whatever the product and item repositories are, these
are that too.

Level building, path-lane climbing and the search boundary stay **in the
application layer**. Had the service port been kept, this logic would have fallen
inside an adapter.

**THE FUTURE SEPARATE SERVER IS NOT CLOSED BY THIS DECISION.** When the tree
genuinely moves out to a separate server, an HTTP-talking implementer of the same
repository ports is written; the application layer does not change. This is the
point of the port: it leaves the migration cost to that day. Opening a module
today pulls that cost forward and in return gave nothing.

### 4 · The `/category-service` HTTP endpoints close

Six endpoints were registered and no one was calling any of them — the desktop
included. An external face that has no equivalent today is a face that has to be
protected: it keeps a row in the `guards` table, keeps a schema in openapi, keeps
a place in the test.

The endpoints the screen uses do not change: all are under `/api/v1/catalog/...`
and not a single line changed on the desktop.

## Clauses falling from and standing in ADR-0044

| Clause | Status |
|---|---|
| §1 source selectable, the setting is the installation's data | **in force** |
| §2 catalog asks through a single outbound port | **fell** — three repository ports (this ADR §3) |
| §3 the port's local and remote two implementers | **fell** — the remote implementer was left to that day (this ADR §3) |
| §4 the service a separate module tree and separate schema; not a context | **fell** — inside Catalog (this ADR §1, §2). The "not a context" part stands: the nine-context list did not change |
| §5 the tree is never carried as a single piece | **in force** |
| §6 the product is bound only to a leaf category | **in force** |
| §7 the mapping is not computed, it is loaded | **in force** |
| §8 the product carries two category bindings | **in force** |
| §9 if the source is unreachable the product is not left without a category | **in force** |

## Why not the alternatives

### Let the module stay, let an exception be written to ADR-0016

Changing a rule to follow the code is the wrong direction. Moreover, the rule to be
changed is one of this project's most useful rules: the schema boundary follows the
module boundary and for this reason the question "who writes this table" always has
a single answer.

### Let the module stay, it will move out to a separate server later

The boundary is drawn by the port, not the module. When the need for a separate
server arises, a second implementer of the port is written and this is one file.
Opening a module today does not get that file written, it only adds three
translation layers.

### Let the tables stay in the `category` schema, let the code enter Catalog

ADR-0016 says "every module reads only its own schema, no `SELECT` to another
schema." If the code is in Catalog and the table is in another schema, the rule is
broken. The schema separation's only benefit — the tables to be moved being clear
— is already readable from the table names.
