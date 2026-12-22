# Identity & Access

- **Date:** 2026-12-01
- **Screen:** Login, user management, activity log
- **OpenSpec change:** `02-identity-access`

## What was requested

The system running securely from the very first user: who logs in, what they can
do, who can see what. JWT-based login (first name + last name + password),
panel-level authorization (RBAC), user/role management, an automatic admin on
first setup, a desktop client (Qt/C++).

## What was done

**Architecture decisions:**

- ADR-0038 "Authorization model" — the role/permission split, panel level, admin
  exemption
- ADR-0039 "Library reliability criterion" — the library selection criterion is
  reliability, not domain

**Domain layer (`modules/identity/internal/domain/`):**

- `user.go` — User aggregate: first name, last name, active flag, role;
  invariants
- `role.go` — 5 roles (admin, yonetici, depo, kargo_hazirlama, pazaryeri) and
  the default panel permission set of each role
- `permission.go` — 12 panel permission keys, effective permission computation
  (role default + user change), admin exemption

**Application layer (`modules/identity/internal/application/`):**

> The placement of this layer was reorganized in stage 03 (ADR-0040):
> `service.go` was removed, and each use case was separated into its own handler
> file. The list below shows the **current state**; at that stage there was a
> single `service.go`.

- `port.go` — outbound port interfaces: UserRepository, RevokedTokenStore,
  LoginAttemptStore, ActivityLogger, TokenIssuer
- `credential.go` — the PasswordHasher interface and the Credential type
- `response.go` — the outbound response types and the domain → response
  conversion
- `command/login_handler.go` — lockout check + password verification + token
  issuance; a single uniform error on a failed attempt (whether the user exists
  does not leak)
- `command/refresh_token_handler.go` — revocation check, a new access token with
  the current role
- `command/logout_handler.go` — writes the jti to the revocation list
- `command/create_user_handler.go` — role validation, password hashing, default
  permissions
- `command/update_user_handler.go` — updating role, active flag, and permissions
- `query/list_users_handler.go` — the user list
- `query/list_activity_handler.go` — the activity log, pagination fix
- `query/check_permission_handler.go` — panel permission query (no HTTP
  endpoint; the middleware calls it through a gateway)

**Infrastructure layer (`modules/identity/internal/infrastructure/`):**

- `user_repository.go` — user CRUD, finding by first + last name, permission
  update
- `revoked_token_store.go` — write/query token revocation
- `login_attempt_store.go` — record a login attempt, threshold computation
- `activity_log.go` — record and list activity
- `password.go` — pbkdf2-sha256, 600,000 iterations, a per-user salt,
  constant-time verification (crypto/subtle)

**API layer (`modules/identity/internal/api/`):**

> This layer was also reorganized in stage 03 (ADR-0040): `handler.go` was
> removed, replaced by a `server.go` that carries only the route table. The
> repeated controller code was moved into `pkg/httpserver.Serve`.

- `server.go` — the route table: which path goes to which handler; an IP-based
  rate limit on the login endpoint (Fiber limiter). The logout endpoint is
  hand-written, because the token is not in the body but in the `Authorization`
  header
- `middleware.go` — AuthMiddleware (Bearer → verify → revocation check →
  context), RequirePerm / RequireAnyPerm (admin exemption, panel permission
  check)

**Module wiring (`modules/identity/`):**

- `module.go` — the Facade and the module's composition root: Deps → Module →
  RegisterRoutes, AuthMiddleware, RequirePerm/RequireAnyPerm, the CheckPermission
  gateway, SeedAdmin. The panel permission keys are exposed here (because
  `main.go` cannot import `internal/`)
- `cleanup.go` — a background job that cleans up expired revocation records

**Token infrastructure (`pkg/token/`):**

- access (15 min) + refresh (7 days) token issuance and verification
- HS256 (golang-jwt/jwt/v5), the signing key from an environment variable

**Shared packages:**

- `pkg/apperr/` — the common error type (Kind → HTTP status mapping)
- `pkg/testdb/` — real-PostgreSQL integration test infrastructure via
  testcontainers

**Database schema (`identity` schema):**

- `users`, `user_permissions`, `revoked_tokens`, `login_attempts`, `activity_log`
- UUIDv7 primary key, a first-name + last-name uniqueness constraint

**Qt desktop client (`fullentegre/desktop/`):**

- `loginwindow` — three separate fields: first name, last name, password; server
  address; auto-login
- `tokenvault` — token storage via Windows Credential Manager
- `apiclient` — Bearer header, automatic refresh, a signal when the session
  expires
- `mainwindow` — role-based menu/panel visibility, logout
- `usermanager` — user list, adding, editing, deactivating; when a role is
  selected the default permissions are checked automatically

**Tests:**

- 3 domain unit tests
- 3 password-hashing tests
- 13 application unit tests (mock-based)
- 11 infrastructure integration tests (testcontainers)
- 5 middleware unit tests
- 1 seed integration test
- Architecture layer test (arch_test) — 15 files, 0 violations

## Context and code

| | |
|---|---|
| Context | Identity & Access |
| Schema and tables | identity.users, identity.user_permissions, identity.revoked_tokens, identity.login_attempts, identity.activity_log |
| Mechanism | JWT (access+refresh), pbkdf2-sha256, RBAC (panel permissions), account lockout, rate limit, token revocation, Windows vault |

## Applied decisions

- [ADR-0005](../../../02-architecture/adr/en/0005-katmanlar.md) — layers and
  dependency direction
- [ADR-0006](../../../02-architecture/adr/en/0006-port-yerlesimi.md) — hexagonal
  architecture
- [ADR-0016](../../../02-architecture/adr/en/0016-veritabani.md) — PostgreSQL
- [ADR-0017](../../../02-architecture/adr/en/0017-migration.md) — per-module
  schema steps
- [ADR-0022](../../../02-architecture/adr/en/0022-kimlik-bilgisi.md) —
  authentication (JWT, HS256)
- [ADR-0024](../../../02-architecture/adr/en/0024-hata-yonetimi.md) — error model
- [ADR-0036](../../../02-architecture/adr/en/0036-guvenlik-tabani.md) — security
  baseline
- [ADR-0038](../../../02-architecture/adr/en/0038-yetkilendirme-modeli.md) —
  authorization model
- [ADR-0039](../../../02-architecture/adr/en/0039-kutuphane-guvenilirlik-olcutu.md) —
  library reliability criterion

## What's next

Setting up the marketplace order operation context. The order module will work
with protected endpoints using the identity module's AuthMiddleware and
RequirePerm middlewares.
