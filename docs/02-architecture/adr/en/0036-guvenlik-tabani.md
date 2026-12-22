# ADR-0036 — Security baseline

- **Status:** Accepted
- **Date:** 2026-11-29
- **Decision-maker:** Software developer and Claude
- **Decision type:** business requirement (the rule list is a technical preference)
- **Related:** [ADR-0016](0016-veritabani.md), [ADR-0022](0022-kimlik-bilgisi.md), [ADR-0024](0024-hata-yonetimi.md), [ADR-0030](0030-derleme-ci.md), [ADR-0031](0031-yedekleme.md), [ADR-0039](0039-kutuphane-guvenilirlik-olcutu.md)
- **Next decision:** §10 (record ownership) **is in force and has not fallen.**
  What the phrase "seller identity" in that clause means in catalog records was
  written in [ADR-0048](0048-katalog-firmanin-ilan-saticinin.md): in the catalog
  the filter is the **company** identity, in listing and order it is the
  **seller** identity. The body of this ADR did not change; all 28 rules are
  valid. Also, the security-only standard-library rule was extended by
  [ADR-0039](0039-kutuphane-guvenilirlik-olcutu.md).

## Context

The application is a product that will be sold. Inside it are sellers' marketplace
API keys, customer information and invoice records.

The scope was kept end to end: from the interface to the backend, from the
database to the backup, every surface touched by an application going live was
addressed.

SQL injection is a known and easily closed surface. But in a multi-seller system
there is another surface that is violated more often and has heavier
consequences: one seller being able to access another seller's data. The list is
therefore not limited to SQL; it extends from identity to transport to the
interface.

## Decision

Six layers, 28 rules.

### A — Identity and session

```
 1  the password is hashed with crypto/pbkdf2 instead of argon2id
    ([ADR-0022](0022-kimlik-bilgisi.md)). Plaintext, md5, sha1 FORBIDDEN.
 2  JWT short-lived (15 min) + refresh token. Signing key in .env.
 3  On logout the token is genuinely invalidated (revocation list).
 4  Rate limit on login attempts + temporary account lock (brute force).
 5  The three access levels are checked on the server at EVERY endpoint.
```

Rule 5: hiding the button in the interface is not enough. The client code can be
changed, authorization checking has to be on the server.

### B — Transport

```
 6  HTTPS/TLS. Between the desktop and the backend too.
 7  Certificate validation is not disabled. InsecureSkipVerify FORBIDDEN.
```

### C — Backend and API

```
 8  SQL always $1,$2. In places that cannot take a parameter, such as ORDER BY,
    switch + allowlist. Input NEVER concatenated into the query text.
 9  Input validation in the api/ DTO ([ADR-0025](0025-dogrulama.md)).
10  RECORD OWNERSHIP: a seller identity filter in every query.
    not "fetch id=5", but "fetch this seller's id=5".
11  Request body size limit (memory exhaustion attack).
12  Rate limit on external endpoints.
13  CORS only known origins. "*" FORBIDDEN.
14  Security headers: CSP, X-Content-Type-Options, X-Frame-Options.
15  No SQL text, file path, stack trace in the error response
    ([ADR-0024](0024-hata-yonetimi.md)).
16  Type and size check on file upload; WE produce the file name.
```

**Rule 10 is the most critical clause in this list.** It is seen far more often
than SQL injection: in a multi-seller system, seller A changes the identity in
the URL and sees seller B's order. This is called unauthorized record access.

Its prevention is single: the query never works with `id` alone, it always works
together with the seller identity. This is enforced at the repository level — a
query function that does not take a seller identity is not written
([ADR-0009](0009-aggregate.md), [ADR-0016](0016-veritabani.md)).

In rule 16, our producing the file name makes path escape (`../../`) impossible.

### D — Interface (React, Qt, Flutter)

```
17  dangerouslySetInnerHTML FORBIDDEN — React's own escaping is used (XSS).
18  The token is NOT in localStorage; httpOnly cookie or in memory.
19  If a cookie is used, SameSite=Strict + CSRF token.
20  No secret goes into the frontend bundle — everything is visible there.
21  On the desktop the token is in the operating system vault (Windows Credential Manager).
```

### E — Database

```
22  The application's DB user has restricted privileges. Not SUPERUSER.
23  Postgres listens only on localhost, closed to the outside.
24  Credentials encrypted ([ADR-0022](0022-kimlik-bilgisi.md)),
    backup encrypted ([ADR-0031](0031-yedekleme.md)).
```

### F — Operations

```
25  govulncheck in CI; if there is a library with a known vulnerability the build is red
    ([ADR-0030](0030-derleme-ci.md)).
26  Secrets are not logged; they are masked ([ADR-0026](0026-gozlemlenebilirlik.md)).
27  Failed logins are recorded.
28  .env not in the repo, file permissions restricted.
```

### Rules enforced by the machine

1, 5, 8 and 25 are not left to human attention:

```
golangci-lint (gosec)   InsecureSkipVerify, weak random number generator,
                        SQL concatenation patterns
govulncheck             known vulnerable library
import test             security libraries leaking across layers
```

The rest are written rules and code review.

### Library rule

The criterion for choosing a library is reliability, not the area
([ADR-0039](0039-kutuphane-guvenilirlik-olcutu.md)): a library with a known
source, widely used and maintained, can be used in security too; a library of
uncertain source, untried, is rejected in every area. Because stdlib is the most
correct tool for encryption and password hashing, it stays there (`crypto/aes`,
`crypto/pbkdf2`); for JWT a mature library is used (`golang-jwt`). The package
list is in [ADR-0022](0022-kimlik-bilgisi.md).

In other areas ready-made libraries are free to use
([ADR-0003](0003-go-ve-fiber.md)).

## Why not the alternatives

### Focusing only on SQL injection

The most well-known vulnerability and it is completely closed by the parameterized
query rule. But rule 10 (record ownership) is violated more often in practice and
its consequence is heavier in a multi-seller system: one seller sees another
seller's order. This is the justification for expanding the list.

### Basing security on secrecy

The assumption "let no one know the endpoints." When `openapi.yaml` is published
([ADR-0035](0035-api-sozlesmesi.md)) this assumption collapses. Rules 5 and 10
provide protection that does not depend on secrecy: even if the attacker knows
the endpoint, they cannot get in if they lack authorization.

### Doing authorization checks in the interface

Hiding the button. The client code can be changed; this is the most common
security mistake. Rule 5 closes this.

### A ready-made security framework (an authorization library such as Casbin)

A rule engine is too much for three access levels. Role checking is a simple
comparison; a library brings complexity and, when misconfigured, silently allows
everything.

### A penetration testing service or a security audit

Correct, but disproportionate at this stage. Because the list was put in writing,
there is a baseline to compare against if an audit is done later.

## Consequences

**Upside**

- The rules are written down; there is a list to compare against in code review.
- Four are automatically enforced, not left to human attention.
- On the security side there is no external dependency; supply chain risk is zero
  in this area.
- Each rule is tied to an ADR; the "why like this" question has an answer.

**Cost**

- Most of the 28 rules rely on code review. In a single-developer project, code
  review is self-performed and this is a weak guarantee.
- Rule 10 adds a seller identity parameter to every repository method; signatures
  grow and reporting queries carry an extra condition.
- JWT was handed to a mature library
  ([ADR-0039](0039-kutuphane-guvenilirlik-olcutu.md)); in return a security
  dependency came in, and its updates are tracked with `govulncheck`. Encryption
  and password hashing are still done by hand (stdlib), with edge cases covered
  by tests.
- The list is not complete. When a new attack surface is added (the mobile
  client's need for a publicly accessible address,
  [ADR-0034](0034-flutter-mobil.md)) this ADR has to be updated.

**Left to the code**

- Where the token revocation list will be kept (in memory, in the DB, or keeping
  the token lifetime short and skipping the revocation list).
- When the backend needs to be exposed externally (the mobile client), which
  method will be used and what it will add to this list.
