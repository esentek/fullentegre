# ADR-0022 — Credential storage

- **Status:** Accepted
- **Date:** 2026-11-29
- **Decision owner:** Software developer
- **Related:** [ADR-0028](0028-yapilandirma.md), [ADR-0031](0031-yedekleme.md), [ADR-0036](0036-guvenlik-tabani.md), [ADR-0039](0039-kutuphane-guvenilirlik-olcutu.md)

## Context

The seventh principle of the domain vision: *"Credentials (API key, password)
are not written into any document, code or record."*

But to be able to make a request to Trendyol the system has to keep that key
somewhere. There is a contradiction to be resolved between the principle and the
need.

A second difficulty is scale: there is a separate key for each seller ×
marketplace pair, and these are entered from the panel. When a new seller is
added tomorrow, adding a line to a file by hand does not work.

There is a trap to watch for: the "let's write plaintext for now, we'll encrypt
later" approach. Later never comes, because plaintext works and nothing breaks.
If encryption is not put in from the start, it is never put in at all.

## Decision

Three places, three different responsibilities:

```
.env    things written once at installation, seller-independent:
           DB_PASSWORD · JWT_SECRET · SMTP password
           SIFRELEME_ANAHTARI              <-- new

DB      seller × marketplace keys, entered from the panel,
        written encrypted with SIFRELEME_ANAHTARI using AES-256-GCM

code    no key. Not a single line.
```

`.env` is read at runtime and does not go into the build. It is in `.gitignore`;
alongside it sits `.env.example`, containing only the key names, with empty
values.

### Encryption

Encryption and key derivation with the Go standard library; a mature library for
JWT ([ADR-0039](0039-kutuphane-guvenilirlik-olcutu.md)). The criterion is not
the domain but reliability: stdlib is the most correct tool for these jobs, and
for JWT a tested library is safer than hand-written code.

| Job | Package |
|---|---|
| Encryption | `crypto/aes` + `crypto/cipher` + `crypto/rand` (AES-256-GCM) |
| Password hash | `crypto/pbkdf2` + `crypto/sha256` (entered the standard library in Go 1.24) |
| JWT signing and verification | `github.com/golang-jwt/jwt/v5` (HS256 only) |
| Constant-time comparison | `crypto/subtle` |
| Identity generation | `crypto/rand` |

Usage:

```go
// panelden "apiKey: ABC123" geldi, DB'ye yazılırken
sifreli, err := crypto.Sifrele(anaAnahtar, "ABC123")

// Trendyol'a istek atarken, DB'den okuyup
acik, err := crypto.Coz(anaAnahtar, sifreli)
```

In JWT verification only `HS256` is accepted; the library is configured so that
it will not accept any other algorithm, and a token whose header names another
algorithm is rejected (algorithm-confusion defense).

## Why not the others

### Plaintext

Protection rests only on the assumption that "no one can access the database
server". When a backup file is copied somewhere ([ADR-0031](0031-yedekleme.md))
all the marketplace accounts go out. A backup file is by definition taken off-
site, so this assumption directly conflicts with the backup decision.

### Writing every seller's key into `.env`

A common path in small projects. It does not work here: keys are entered from
the panel and the number of sellers is variable. When a new seller is added you
have to add a line to the file by hand and restart the application.

### The operating system's credential vault (Windows Credential Manager, DPAPI)

More secure than keeping the master key in a file. The cost: OS-dependent code,
and access to the vault is tied to the user account the application runs under.
On the desktop client this method is used
([ADR-0036](0036-guvenlik-tabani.md), rule 21) but on the server side `.env` is
enough: an attacker running on the same machine can access it in either case.

### An external secrets manager (HashiCorp Vault, AWS Secrets Manager)

The right solution, the wrong scale. Installing and operating Vault on a single
office computer brings more risk than what it protects — Vault itself also has
to be backed up and unlocked at startup.

### Password hash with `golang.org/x/crypto/argon2`

Argon2id is a stronger password-hash algorithm than PBKDF2. Under the new
library criterion ([ADR-0039](0039-kutuphane-guvenilirlik-olcutu.md))
`golang.org/x/crypto` (the Go team's own repository) is now usable; so the
option is open. Still, `crypto/pbkdf2` was preferred: it is already in the
standard library, it works, and Argon2's advantage is marginal for this
installation. Not changing working code for a marginal gain fits the new
criterion's limit of "stdlib stays if it is the best tool".

## Consequences

**Upside**

- If a database backup is copied to a USB stick and lost, the encrypted text
  inside means nothing. The master key is in `.env` and does not go into the
  backup.
- Encryption and key derivation are stdlib; in these two jobs there is no
  external dependency. JWT was given to a mature library
  ([ADR-0039](0039-kutuphane-guvenilirlik-olcutu.md)).
- Principle 7 holds: no key in code, documents, or commits. The record holds
  encrypted text, not the key itself.

**Cost**

- If `SIFRELEME_ANAHTARI` is lost, all marketplace information has to be entered
  again. Backing up the key itself is the user's responsibility and there is no
  mechanism enforcing it.
- Every read is a decryption; negligible but not free.
- The JWT library is a security dependency; when a vulnerability is disclosed,
  updating it must be tracked (`govulncheck` enforces this in CI). The surface
  is reduced by restricting verification to `HS256` only.
- `SELECT ... WHERE credentials LIKE ...` cannot be done over an encrypted
  field; if a search need arises a separate solution is required.

**Left to the code**

- When the master key needs rotation, a maintenance job to re-encrypt the
  existing records will be written. Not present in the first release.
