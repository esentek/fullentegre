# ADR-0039 — Library reliability criterion

- **Status:** Accepted
- **Date:** 2026-12-01
- **Decision-maker:** Software developer and Claude
- **Decision type:** technical preference
- **Related:** [ADR-0003](0003-go-ve-fiber.md), [ADR-0022](0022-kimlik-bilgisi.md), [ADR-0030](0030-derleme-ci.md), [ADR-0036](0036-guvenlik-tabani.md)

## Context

The previous rule ([ADR-0022](0022-kimlik-bilgisi.md),
[ADR-0036](0036-guvenlik-tabani.md)): security and encryption are done only with
the Go standard library; a third-party library is forbidden in this area.

This rule was written too narrowly. The real intent was not "stdlib in security";
the intent was **not to bring libraries of uncertain source, little-used, untried,
into the project.** The rule put the criterion in the wrong place: it took the
*area* (whether or not it is security) as the distinguishing factor, whereas the
real criterion is the library's *reliability*.

The concrete problem arose with JWT. The rule forbids the mature and widespread
`golang-jwt/jwt` library and has JWT signing/verification written by hand.
Hand-written security code has its own risk: there is no community review,
vulnerabilities appear to be "absent" only because they have not been discovered.
golang-jwt is used in production by projects such as MinIO, Rancher and the Google
Cloud SDK; its vulnerabilities (e.g. CVE-2025-30204) are found and patched.

## Decision

**The criterion for choosing a library is not the area, but reliability.**

If a library satisfies these three, it can be used anywhere in the project —
including security:

```
1  Known source    a known maintainer or organization
2  Widespread       used in production, in recognized projects
3  Maintained       its vulnerabilities are tracked and patched
```

Two boundaries:

- **stdlib is still preferred.** If the standard library is the best tool for a
  job (e.g. `crypto/aes` for AES-256-GCM) no library is added. A mature library
  is also *acceptable* in security, but not *mandatory* — working stdlib code is
  not broken for the sake of a library.
- **Libraries of uncertain source, little-used, of dubious maintenance are
  rejected** — in every area, not only in security.

Concrete results:

```
JWT             golang-jwt/jwt/v5 is used (hand-writing dropped)
Password hash   crypto/pbkdf2 (stdlib) stays — it works, not changed
API encryption  crypto/aes AES-256-GCM (stdlib) stays — the most correct tool
```

This ADR replaces the "only stdlib in security" clause of
[ADR-0022](0022-kimlik-bilgisi.md) and
[ADR-0036](0036-guvenlik-tabani.md) with this criterion. The rest of those ADRs
(`.env` secrets, AES-256-GCM, pbkdf2, record ownership, the other 28 rules) is in
force.

## Why not the alternatives

### The old "only stdlib in security" rule

Its intent was correct — to zero out supply chain risk in the security area. But
too sharp: it also forbids a library such as `golang-jwt`, which everyone uses and
which is tested, and has security-critical code written by hand. The risk of
hand-writing is not smaller than the supply chain risk of the library.

### Making every library free

Freedom without criteria. When a package of uncertain source, little downloaded,
enters the dependency tree, the door to a supply chain attack is opened. This is
exactly what is rejected; the rule makes reliability mandatory.

### Using no third-party library at all

Squeezing the whole project into stdlib is not realistic and is not being done
anyway: mature libraries such as Fiber, pgx, zap ([ADR-0003](0003-go-ve-fiber.md))
were accepted from the start. This ADR establishes consistency by binding the
security area too to the same criterion.

## Consequences

**Upside**

- The security-critical JWT code was handed to a mature library; edge cases such
  as algorithm confusion are tested not by us but by the community.
- The rule is consistent: the same criterion (reliability) in every area. There is
  no separate, hard-to-explain exception for security.

**Cost**

- golang-jwt is a security dependency; when a vulnerability appears the update has
  to be tracked. `govulncheck` catches this in CI
  ([ADR-0030](0030-derleme-ci.md), [ADR-0036](0036-guvenlik-tabani.md) rule 25).
- The "reliable" criterion requires judgment; for a borderline library a decision
  has to be made case by case.

**Left to the code**

- golang-jwt is configured to accept only `HS256` in verification; a token
  carrying another algorithm is rejected (algorithm confusion defense).
