# Authentication Glossary

How the system authenticates callers end-to-end — from login to per-request JWT validation.

---

## JWT structure

An **access token** is a short-lived (15 min) HMAC-signed JWT. Key claims:

| Claim | Type | Meaning |
|---|---|---|
| `sub` | string | User ID (UUID) |
| `jti` | string | Unique token ID — used for revocation |
| `role` | string | Platform-wide internal role (e.g. `INTERNAL_ADMIN`) |
| `org_roles` | `[]string` | Per-org role entries for the caller |
| `kind` | string | `"ACCESS"` or `"REFRESH"` |

> **`org_roles` contains IDs, not names.**
> Each entry in the `org_roles` claim is an org-role **ID** (UUID), not a human-readable role name.
> The server resolves names from the database after validating the token.

---

## Authentication flow

1. Client sends credentials → `Login` RPC.
2. `auth` usecase verifies the password (bcrypt), checks `IsActive`, and calls `issueTokenPair`.
3. `issueTokenPair` mints an access token (JWT) + refresh token, persists both in the token store.
4. Access token is returned in the response body; refresh token is set as an `HttpOnly` cookie.
5. On subsequent requests, the middleware validates the JWT signature and expiry, then sets claims on context via `cserver.SetAuthClaims`.
6. Per-org context (org ID + org roles) is resolved and set separately via `cserver.SetOrgContext`.

---

## Token refresh

- The refresh token cookie is sent automatically by the browser on calls to the `Refresh` RPC.
- The server validates the stored refresh token (checks revocation), issues a new token pair, and rotates (invalidates the old refresh token).
- The web app holds the access token in memory only — never in `localStorage`.

---

## Revocation

- Logout calls `Revoke`, which deletes the token-store entry for the `jti`.
- The middleware rejects any token whose `jti` is not present in the store (even if the JWT signature is valid).

---

## Context helpers (Go)

| Helper | What it reads |
|---|---|
| `cserver.UserIDFromCtx(ctx)` | `sub` claim — the authenticated user's ID |
| `cserver.RoleFromCtx(ctx)` | `role` claim — the platform-wide role string |
| `cserver.OrgRolesFromCtx(ctx)` | `org_roles` claim — list of org-role **IDs** |
| `cserver.JTIFromCtx(ctx)` | `jti` claim |
