# ADR-0038 — Authorization model

- **Status:** Accepted
- **Date:** 2026-11-30
- **Decision-maker:** Software developer and Claude
- **Decision type:** business requirement (the model is a technical preference)
- **Related:** [ADR-0036](0036-guvenlik-tabani.md), [ADR-0004](0004-modul-siniri.md), [ADR-0005](0005-katmanlar.md), [ADR-0012](0012-gateway.md), [ADR-0016](0016-veritabani.md)

## Context

People will log in to the application: admin, manager, warehouse supervisor,
order shipping/preparation supervisor, marketplace product management supervisor.
The screens each will access are different. The warehouse worker has no business
in the order panel; the shipper has no business in product management.

[ADR-0036](0036-guvenlik-tabani.md) rule 5 says "authorization is checked on the
server at every endpoint" but does not define **with which model** it will be
checked. This ADR fills that gap: on what basis is authorization granted, how is
it represented.

Let us separate one confusion up front. The "three access levels" in ADR-0036 and
in the business model document are the **seller data** axis — how we see which
seller's marketplace data (our own account / a seller whose panel we access / a
seller we cannot access). The **application user's authorization**, which is the
subject of this ADR, is a separate axis. A warehouse supervisor is an application
user; they have nothing to do with the seller access level. The two axes do not
get mixed together.

Constraint: [ADR-0036](0036-guvenlik-tabani.md) has already rejected a ready-made
authorization library (such as Casbin). The model will be kept manual and simple.

## Decision

Seven clauses.

```
1  Role and permission are SEPARATE concepts.
   Permission = the right to access a single panel.
   Role       = a name given to a set of permissions.

2  Authorization is at the PANEL level. There is no operation level.
   A user who accesses a panel performs all operations of that panel.

3  Roles are FIXED in the code: admin, manager, warehouse supervisor,
   shipping/preparation supervisor, marketplace supervisor.
   Admin is built in and cannot be deleted.

4  Each role carries a DEFAULT panel permission set.
   When a user is created, the default of the selected role is applied;
   admin can change them one by one.
   Effective permission = role default + user-specific change.

5  Admin is EXEMPT from panel permission checking; accesses them all.

6  Panel permission keys come from a fixed list and correspond to the
   bounded context panels. The live order screen has no key — it is an
   open endpoint.

7  Authorization is checked on the SERVER at every endpoint (ADR-0036 rule 5).
   Hiding a menu in the interface is not authorization.
```

How the model will be represented in the code (roles as a map in the code,
permissions as a per-user table, what the token carries) is the job not of this
ADR but of the relevant change's `design.md`.

## Why not the alternatives

### Operation-level fine-grained authorization

A separate "view / edit / delete" permission on each panel. It gives full control
but the user-creation form is filled with dozens of checkboxes, most of which are
never used. Our roles already divide along panels: the shipper and the warehouse
worker look at different panels, they do not perform different operations in the
same panel. Destructive operations such as deleting an order are already rare and
stay within the panel. The cost of fine-graining does not return its value.
Rejected; if needed, an operation distinction can be added later in a single panel
(order) and this ADR expands.

### A ready-made authorization library (Casbin)

A rule engine is too much for this scale. Role checking is a simple comparison;
the library brings complexity and, when misconfigured, silently allows everything.
[ADR-0036](0036-guvenlik-tabani.md) had already rejected this; it is repeated here.

### Keeping roles in the database and providing "add/remove role"

Roles could have been put in a table and managed from the interface. But the role
set is fixed and small; the admin exemption is a code behavior (a comparison), not
expressed with a table. Putting it in a table means an "add role" screen, a
permission-role join table and the management of those — unwanted complexity. The
developer's own wish was also a fixed role. Rejected.

### Pure role-based (no user-specific permission)

Binding permissions only to the role makes per-user fine-tuning impossible. Yet it
may be necessary to open one more panel for a warehouse worker exceptionally. Role
default + user-specific change gives this flexibility simply. Rejected.

### Attribute-based authorization (ABAC)

A rule-based model such as "access if the user's department is X and the time is
09–18." Too general; this application's need is fixed access to fixed panels.
Disproportionate. Rejected.

## Consequences

**Upside**

- Simple: a permission is a text-key comparison, a role is a map. Written by hand,
  tested, with a low margin for error.
- The form is plain: when a role is selected the checkboxes come in checked,
  changed if needed.
- The admin exemption is a fast path: no permission query is made on admin
  requests.
- No external dependency; compatible with [ADR-0036](0036-guvenlik-tabani.md)'s
  library rule.

**Cost**

- The panel level cannot say "let them see it but not perform this operation." If
  an operation distinction is needed in a panel, this ADR has to expand.
- Roles are fixed in the code; adding a new role is a code change (not a database
  change).
- Every new module has to add its own panel permission key to this list; if
  forgotten, the panel stays open without authorization. Caught by code review.

**Left to the code**

- The full list of panel permission keys. The initial list is in the relevant
  change's `design.md`; it grows as modules are added.
- Where in the code the effective permission and the role default are kept (a
  per-user table or a role map) — `design.md`.
