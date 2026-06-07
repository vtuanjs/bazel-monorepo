# IAM Service Architecture

Complete API contracts, DB models, and architecture notes.

---

## Table of Contents

1. [Tech Stack](#tech-stack)
2. [Architecture Overview](#architecture-overview)
3. [Database Models](#database-models)
4. [Enums](#enums)
5. [Shared Types](#shared-types)
6. [API Contracts](#api-contracts)
   - [AuthService](#authservice)
   - [UserService](#userservice)
   - [OrganizationService](#organizationservice)
   - [FeatureFlagService](#featureflagservice)
   - [OrgConfigService](#orgconfigservice)
   - [HealthService](#healthservice)
7. [Auth Middleware](#auth-middleware)
8. [Pagination](#pagination)
9. [Key Business Rules](#key-business-rules)

---

## Tech Stack

| Concern   | Library                               |
|-----------|---------------------------------------|
| Framework | ConnectRPC (h2c on port 8083)         |
| Queries   | sqlc / pgx                            |
| Database  | PostgreSQL (UUID v7)                  |
| Auth      | `golang-jwt/jwt`                      |
| Password  | `golang.org/x/crypto/bcrypt` (cost=10)|
| Config    | env vars via `os.Getenv`              |

---

## Architecture Overview

```
ConnectRPC Server (h2c, port 8083)
  ├── AuthService              — public
  ├── UserService              — per-procedure auth (public / JWT / JWT+is_internal)
  ├── OrganizationService      — JWT + is_internal
  ├── FeatureFlagService       — JWT + is_internal (write); JWT (read / IsEnabled)
  ├── OrgConfigService         — JWT + is_internal (write); JWT (read, own org only)
  └── HealthService            — public

Middleware chain (applied globally):
  1. Rate limiter       — 80 req / 20 s per IP (Redis-backed)
  2. Auth interceptor   — JWT from Authorization: Bearer header
  3. Role interceptor   — per-handler RBAC gate
  4. Error handler      — maps errs codes → ConnectRPC status codes
  5. Logging interceptor

CQRS: Commands (writes) and Queries (reads) are separate handlers.
All writes are transactional.
All deletes are SOFT (set deleted_at, never DELETE row).
All entities carry created_by_id / updated_by_id audit fields.
```

---

## Database Models

### Normal Forms Analysis

| NF      | Status | Notes                                                                                                                                                                             |
|---------|--------|-----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| **1NF** | ✓      | JSONB columns (`metadata`, `device_info`) are technically non-atomic but pragmatically acceptable — always read/written as a unit, never queried field-by-field.                  |
| **2NF** | ✓      | All tables use single-column surrogate PKs. Junction tables (`internal_roles_on_permissions`, `org_roles_on_permissions`) have composite PKs with no partial deps.                |
| **3NF** | ✓      | `org_members.org_id` is enforced consistent with `role_id` via `FOREIGN KEY (org_id, role_id) REFERENCES org_roles(org_id, id)`. No transitive dependencies remain.              |

**Pragmatic exceptions (acceptable):** JSONB columns for `address`, `metadata`, `device_info` — opaque structured objects always read/written as a unit and never queried field-by-field in SQL.

---

### PostgreSQL DDL conventions

- Primary key: `uuid_generate_v7()` (except organizations which use a serial-based code)
- Organization PK: `org_code_autoincrement_generate()` — sequential alphanumeric code
- Soft delete: `deleted_at TIMESTAMPTZ NULL`
- Optimistic lock: `version INT NOT NULL DEFAULT 0`

---

### users

```sql
CREATE TABLE users (
  id                   TEXT        PRIMARY KEY DEFAULT uuid_generate_v7(),
  created_at           TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at           TIMESTAMPTZ,
  deleted_at           TIMESTAMPTZ,
  version              INT         NOT NULL DEFAULT 0,
  created_by_id        TEXT        REFERENCES users(id),
  updated_by_id        TEXT        REFERENCES users(id),

  is_internal          BOOLEAN     NOT NULL DEFAULT FALSE,
  email                TEXT        NOT NULL UNIQUE,
  password             TEXT        NOT NULL,   -- bcrypt hash

  salutation           TEXT,                   -- Mr | Mrs | Ms
  first_name           TEXT,
  last_name            TEXT,
  name                 TEXT        NOT NULL,

  avatar_url           TEXT,
  last_login           TIMESTAMPTZ,
  change_pass_required BOOLEAN     NOT NULL DEFAULT TRUE,
  locked               BOOLEAN     NOT NULL DEFAULT FALSE,
  activated            BOOLEAN     NOT NULL,
  ref_id               TEXT,
  ref_description      TEXT
);
```

---

### organizations

```sql
CREATE TABLE organizations (
  id            TEXT        PRIMARY KEY DEFAULT org_code_autoincrement_generate(),
  created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at    TIMESTAMPTZ,
  deleted_at    TIMESTAMPTZ,
  version       INT         NOT NULL DEFAULT 0,
  created_by_id TEXT        REFERENCES users(id),
  updated_by_id TEXT        REFERENCES users(id),

  app           TEXT        NOT NULL,   -- WMS | TMS | OMS | PLATFORM | IAM
  name          TEXT        NOT NULL,
  logo_url      TEXT,
  locked        BOOLEAN     NOT NULL DEFAULT FALSE,
  metadata      JSONB,
  address       TEXT,
  owner_id      TEXT        REFERENCES users(id)
);
```

---

### permissions

For org (normal) users. Managed via DB migrations only — IDs are set manually in the migration script.

```sql
CREATE TABLE permissions (
  id            TEXT        PRIMARY KEY,
  name          TEXT        NOT NULL,
  type          TEXT        NOT NULL,
  display_order INT         NOT NULL DEFAULT 50,
  deleted_at    TIMESTAMPTZ
);
```

---

### internal_permissions

For internal users. Managed via DB migrations only — IDs are set manually in the migration script.

```sql
CREATE TABLE internal_permissions (
  id            TEXT        PRIMARY KEY,
  name          TEXT        NOT NULL,
  type          TEXT        NOT NULL,
  display_order INT         NOT NULL DEFAULT 50,
  deleted_at    TIMESTAMPTZ
);
```

---

### internal_roles

```sql
CREATE TABLE internal_roles (
  id            TEXT        PRIMARY KEY DEFAULT uuid_generate_v7(),
  created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at    TIMESTAMPTZ,
  deleted_at    TIMESTAMPTZ,
  version       INT         NOT NULL DEFAULT 0,
  created_by_id TEXT        REFERENCES users(id),
  updated_by_id TEXT        REFERENCES users(id),

  name          TEXT        NOT NULL,
  description   TEXT,
  is_system     BOOLEAN     NOT NULL DEFAULT FALSE
);
```

---

### internal_roles_on_permissions

```sql
CREATE TABLE internal_roles_on_permissions (
  id            TEXT        UNIQUE NOT NULL DEFAULT uuid_generate_v7(),
  created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
  created_by_id TEXT        REFERENCES users(id),

  role_id       TEXT        NOT NULL REFERENCES internal_roles(id),
  permission_id TEXT        NOT NULL REFERENCES internal_permissions(id),

  PRIMARY KEY (role_id, permission_id)
);
```

---

### internal_role_users

```sql
CREATE TABLE internal_role_users (
  id            TEXT        PRIMARY KEY DEFAULT uuid_generate_v7(),
  created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at    TIMESTAMPTZ,
  deleted_at    TIMESTAMPTZ,
  version       INT         NOT NULL DEFAULT 0,
  created_by_id TEXT        REFERENCES users(id),
  updated_by_id TEXT        REFERENCES users(id),

  user_id       TEXT        NOT NULL REFERENCES users(id),
  role_id       TEXT        NOT NULL REFERENCES internal_roles(id),

  UNIQUE (user_id, role_id)
);
```

---

### org_roles

```sql
CREATE TABLE org_roles (
  id            TEXT        PRIMARY KEY DEFAULT uuid_generate_v7(),
  created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at    TIMESTAMPTZ,
  deleted_at    TIMESTAMPTZ,
  version       INT         NOT NULL DEFAULT 0,
  created_by_id TEXT        REFERENCES users(id),
  updated_by_id TEXT        REFERENCES users(id),

  name          TEXT        NOT NULL,
  is_system     BOOLEAN     NOT NULL DEFAULT FALSE,
  org_id        TEXT        NOT NULL REFERENCES organizations(id),
  description   TEXT,

  UNIQUE (org_id, id)
);
```

---

### org_roles_on_permissions

```sql
CREATE TABLE org_roles_on_permissions (
  id            TEXT        UNIQUE NOT NULL DEFAULT uuid_generate_v7(),
  created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
  created_by_id TEXT        REFERENCES users(id),

  role_id       TEXT        NOT NULL REFERENCES org_roles(id),
  permission_id TEXT        NOT NULL REFERENCES permissions(id),

  PRIMARY KEY (role_id, permission_id)
);
```

---

### org_members

```sql
CREATE TABLE org_members (
  id              TEXT        PRIMARY KEY DEFAULT uuid_generate_v7(),
  created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at      TIMESTAMPTZ,
  deleted_at      TIMESTAMPTZ,
  version         INT         NOT NULL DEFAULT 0,
  created_by_id   TEXT        REFERENCES users(id),
  updated_by_id   TEXT        REFERENCES users(id),

  org_id          TEXT        NOT NULL REFERENCES organizations(id),
  user_id         TEXT        NOT NULL REFERENCES users(id),
  role_id         TEXT        NOT NULL,

  disabled        BOOLEAN     NOT NULL DEFAULT FALSE,
  job_title       TEXT,
  is_main_contact BOOLEAN,

  UNIQUE (user_id, org_id),
  FOREIGN KEY (org_id, role_id) REFERENCES org_roles (org_id, id)
);
```

---

### refresh_tokens

```sql
CREATE TABLE refresh_tokens (
  id               TEXT        PRIMARY KEY DEFAULT uuid_generate_v7(),
  created_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at       TIMESTAMPTZ,
  version          INT         NOT NULL DEFAULT 0,

  user_id          TEXT        NOT NULL REFERENCES users(id),
  refresh_token_id TEXT        NOT NULL,
  device_info      JSONB,
  expired_at       TIMESTAMPTZ NOT NULL
);
```

---

### feature_flags

Managed via DB migrations only — IDs are set manually in the migration script.

```sql
CREATE TABLE feature_flags (
  id             TEXT        PRIMARY KEY,
  created_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at     TIMESTAMPTZ,
  deleted_at     TIMESTAMPTZ,
  version        INT         NOT NULL DEFAULT 0,
  created_by_id  TEXT        REFERENCES users(id),
  updated_by_id  TEXT        REFERENCES users(id),

  name           TEXT        NOT NULL UNIQUE,  -- slug key, e.g. "new_dashboard"
  description    TEXT,
  enabled        BOOLEAN     NOT NULL DEFAULT FALSE,
  org_percentage SMALLINT    NOT NULL DEFAULT 0 CHECK (org_percentage BETWEEN 0 AND 100)
);
```

---

### feature_flag_orgs

Explicit per-org overrides. An org listed here is always enabled for that flag (regardless of `enabled` or `org_percentage`).

```sql
CREATE TABLE feature_flag_orgs (
  id              TEXT        UNIQUE NOT NULL DEFAULT uuid_generate_v7(),
  created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
  created_by_id   TEXT        REFERENCES users(id),

  feature_flag_id TEXT        NOT NULL REFERENCES feature_flags(id),
  org_id          TEXT        NOT NULL REFERENCES organizations(id),

  PRIMARY KEY (feature_flag_id, org_id)
);
```

---

### config_keys

Registry of valid org-config keys. Managed via DB migrations only — IDs are set manually in the migration script.

```sql
CREATE TABLE config_keys (
  id            TEXT        PRIMARY KEY,
  created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at    TIMESTAMPTZ,
  deleted_at    TIMESTAMPTZ,
  version       INT         NOT NULL DEFAULT 0,
  created_by_id TEXT        REFERENCES users(id),
  updated_by_id TEXT        REFERENCES users(id),

  name          TEXT        NOT NULL UNIQUE,  -- slug key, e.g. "max_users"
  description   TEXT,
  value_type    TEXT        NOT NULL DEFAULT 'string'  -- string | boolean | number | json
);
```

---

### org_configs

Per-org key/value configuration. One row per `(org_id, key_id)` pair. `key_id` is a FK to `config_keys.id` — only registered keys can be set.

```sql
CREATE TABLE org_configs (
  id            TEXT        PRIMARY KEY DEFAULT uuid_generate_v7(),
  created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at    TIMESTAMPTZ,
  deleted_at    TIMESTAMPTZ,
  version       INT         NOT NULL DEFAULT 0,
  created_by_id TEXT        REFERENCES users(id),
  updated_by_id TEXT        REFERENCES users(id),

  org_id        TEXT        NOT NULL REFERENCES organizations(id),
  key_id        TEXT        NOT NULL REFERENCES config_keys(id),
  value         TEXT        NOT NULL,

  UNIQUE (org_id, key_id)
);
```

---

## Enums

```go
type UserSalutation string
const (
    SalutationMr  UserSalutation = "Mr"
    SalutationMrs UserSalutation = "Mrs"
    SalutationMs  UserSalutation = "Ms"
)

type AppType string
const (
    AppWMS      AppType = "WMS"
    AppTMS      AppType = "TMS"
    AppOMS      AppType = "OMS"
    AppPlatform AppType = "PLATFORM"
    AppIAM      AppType = "IAM"
)
```

---

## Shared Types

```go
type CurrentDevice struct {
    ID             string `json:"id,omitempty"`
    Name           string `json:"name,omitempty"`
    Platform       string `json:"platform,omitempty"`
    Version        string `json:"version,omitempty"`
    OneSignalToken string `json:"oneSignalToken,omitempty"`
    Locale         string `json:"locale,omitempty"` // en | vi
}
```

---

## API Contracts

All services use ConnectRPC (proto3). Package: `iam.v1`. Errors use ConnectRPC status codes — no response envelope wrapping.

```proto
syntax = "proto3";
package iam.v1;
option go_package = "github.com/vtuanjsorg/monorepo/libs/go/buf/iam/v1;iamv1";
```

---

### AuthService

Public — no JWT required.

```proto
message CurrentDeviceMessage {
  string id       = 1;
  string name     = 2;
  string platform = 3;
  string version  = 4;
  string locale   = 5;
}

service AuthService {
  rpc Login(LoginRequest)                 returns (LoginResponse) {}
  rpc LoginCode(LoginCodeRequest)         returns (LoginCodeResponse) {}
  rpc LoginByCode(LoginByCodeRequest)     returns (LoginByCodeResponse) {}
  rpc RefreshLogin(RefreshLoginRequest)   returns (RefreshLoginResponse) {}
  rpc GenerateToken(GenerateTokenRequest) returns (GenerateTokenResponse) {}
  rpc Logout(LogoutRequest)               returns (LogoutResponse) {}
}

message LoginRequest {
  string username = 1; // email
  string password = 2;
}
message LoginResponse {
  string id                  = 1;
  string name                = 2;
  string email               = 3;
  string token               = 4;
  int64  expired             = 5; // Unix ms
  bool   is_internal         = 6;
  bool   change_pass_required = 7;
}

message LoginCodeRequest {
  string username = 1;
  string password = 2;
}
message LoginCodeResponse {
  string code    = 1; // base64-encoded
  int64  expired = 2; // Unix ms
}

message LoginByCodeRequest {
  string code = 1;
}
message LoginByCodeResponse {
  string id                  = 1;
  string name                = 2;
  string email               = 3;
  string token               = 4;
  int64  expired             = 5;
  bool   is_internal         = 6;
  bool   change_pass_required = 7;
}

// RefreshLogin = "login with persistent session" — returns both access + refresh tokens.
// Use GenerateToken to silently rotate tokens once a refresh token exists.
message RefreshLoginRequest {
  string username = 1;
  string password = 2;
}
message RefreshLoginResponse {
  string id                    = 1;
  string name                  = 2;
  string email                 = 3;
  string token                 = 4;
  int64  expired               = 5;
  bool   is_internal           = 6;
  bool   change_pass_required  = 7;
  string refresh_token         = 8;
  int64  refresh_token_expired = 9; // Unix ms
}

message GenerateTokenRequest {
  string refresh_token = 1;
}
message GenerateTokenResponse {
  string access_token              = 1;
  int64  access_token_expires_at   = 2; // Unix ms
  string refresh_token             = 3;
  int64  refresh_token_expires_at  = 4; // Unix ms
}

message LogoutRequest {
  string refresh_token = 1;
}
message LogoutResponse {}
```

---

### UserService

Auth is per-procedure (ConnectRPC interceptors applied at handler registration).

```proto
message UserMessage {
  string id                  = 1;
  bool   is_internal         = 2;
  string email               = 3;
  string salutation          = 4;
  string first_name          = 5;
  string last_name           = 6;
  string name                = 7;
  string avatar_url          = 8;
  bool   change_pass_required = 9;
  bool   locked              = 10;
  bool   activated           = 11;
  string ref_id              = 12;
  string ref_description     = 13;
  string last_login          = 14;
  string created_at          = 15;
  string updated_at          = 16;
}

service UserService {
  // public
  rpc RegisterUser(RegisterUserRequest)             returns (RegisterUserResponse) {}
  rpc VerifyEmail(VerifyEmailRequest)               returns (VerifyEmailResponse) {}
  rpc ResendVerification(ResendVerificationRequest) returns (ResendVerificationResponse) {}
  rpc ForgotPassword(ForgotPasswordRequest)         returns (ForgotPasswordResponse) {}
  rpc ResetPassword(ResetPasswordRequest)           returns (ResetPasswordResponse) {}

  // JWT required
  rpc GetCurrentUser(GetCurrentUserRequest) returns (GetCurrentUserResponse) {}
  rpc ChangePassword(ChangePasswordRequest) returns (ChangePasswordResponse) {}

  // JWT + is_internal
  rpc ListUsers(ListUsersRequest)       returns (ListUsersResponse) {}
  rpc GetUser(GetUserRequest)           returns (GetUserResponse) {}
  rpc ActivateUser(ActivateUserRequest) returns (ActivateUserResponse) {}
  rpc BlockUser(BlockUserRequest)       returns (BlockUserResponse) {}
  rpc UnlockUser(UnlockUserRequest)     returns (UnlockUserResponse) {}
}

message RegisterUserRequest {
  string email      = 1;
  string password   = 2;
  string name       = 3;
  string salutation = 4;
  string first_name = 5;
  string last_name  = 6;
}
message RegisterUserResponse {
  UserMessage user = 1;
}

message VerifyEmailRequest {
  string code = 1;
}
message VerifyEmailResponse {
  UserMessage user = 1;
}

message ResendVerificationRequest {
  string username = 1;
}
message ResendVerificationResponse {
  string message = 1;
}

message ForgotPasswordRequest {
  string username = 1;
}
message ForgotPasswordResponse {
  UserMessage user = 1;
}

message ResetPasswordRequest {
  string code         = 1;
  string new_password = 2;
}
message ResetPasswordResponse {
  UserMessage user = 1;
}

message GetCurrentUserRequest {
  bool   include_permissions = 1;
  string org_id              = 2;
}
message GetCurrentUserResponse {
  UserMessage      user        = 1;
  repeated string  permissions = 2;
}

message ChangePasswordRequest {
  string old_password = 1;
  string new_password = 2;
}
message ChangePasswordResponse {
  UserMessage user = 1;
}

message UserFilter {
  bool is_internal = 1;
  bool activated   = 2;
  bool locked      = 3;
}

message ListUsersRequest {
  UserFilter        filter     = 1;
  PaginationRequest pagination = 2;
}
message ListUsersResponse {
  repeated UserMessage users      = 1;
  PaginationResponse   pagination = 2;
}

message GetUserRequest {
  string id = 1;
}
message GetUserResponse {
  UserMessage user = 1;
}

message ActivateUserRequest {
  string id = 1;
}
message ActivateUserResponse {
  UserMessage user = 1;
}

message BlockUserRequest {
  string id = 1;
}
message BlockUserResponse {
  UserMessage user = 1;
}

message UnlockUserRequest {
  string id = 1;
}
message UnlockUserResponse {
  UserMessage user = 1;
}
```

---

### OrganizationService

Requires: JWT + is_internal.

```proto
message PermissionMessage {
  string id            = 1;
  string name          = 2;
  string type          = 3;
  int32  display_order = 4;
}

message RoleMessage {
  string                   id          = 1;
  string                   name        = 2;
  string                   description = 3;
  bool                     is_system   = 4;
  repeated PermissionMessage permissions = 5;
  string                   created_at  = 6;
  string                   updated_at  = 7;
}

message OrganizationMessage {
  string id         = 1;
  string app        = 2;
  string name       = 3;
  string logo_url   = 4;
  bool   locked     = 5;
  string metadata   = 6;
  string address    = 7;
  string owner_id   = 8;
  string created_at = 9;
  string updated_at = 10;
}

message OrgRoleMessage {
  string                   id          = 1;
  string                   name        = 2;
  bool                     is_system   = 3;
  string                   org_id      = 4;
  string                   description = 5;
  repeated PermissionMessage permissions = 6;
  string                   created_at  = 7;
  string                   updated_at  = 8;
}

message OrgMemberMessage {
  string id              = 1;
  string org_id          = 2;
  string user_id         = 3;
  string role_id         = 4;
  bool   disabled        = 5;
  string job_title       = 6;
  bool   is_main_contact = 7;
  string created_at      = 8;
  string updated_at      = 9;
}

service OrganizationService {
  rpc CreateOrganization(CreateOrganizationRequest) returns (CreateOrganizationResponse) {}
  rpc UpdateOrganization(UpdateOrganizationRequest) returns (UpdateOrganizationResponse) {}
  rpc DeleteOrganization(DeleteOrganizationRequest) returns (DeleteOrganizationResponse) {}
  rpc GetOrganization(GetOrganizationRequest)       returns (GetOrganizationResponse) {}
  rpc ListOrganizations(ListOrganizationsRequest)   returns (ListOrganizationsResponse) {}

  rpc CreateOrgRole(CreateOrgRoleRequest)           returns (CreateOrgRoleResponse) {}
  rpc UpdateOrgRole(UpdateOrgRoleRequest)           returns (UpdateOrgRoleResponse) {}
  rpc DeleteOrgRole(DeleteOrgRoleRequest)           returns (DeleteOrgRoleResponse) {}
  rpc GetOrgRole(GetOrgRoleRequest)                 returns (GetOrgRoleResponse) {}
  rpc ListOrgRoles(ListOrgRolesRequest)             returns (ListOrgRolesResponse) {}

  rpc CreateOrgMember(CreateOrgMemberRequest)       returns (CreateOrgMemberResponse) {}
  rpc UpdateOrgMember(UpdateOrgMemberRequest)       returns (UpdateOrgMemberResponse) {}
  rpc DeleteOrgMember(DeleteOrgMemberRequest)       returns (DeleteOrgMemberResponse) {}
  rpc GetOrgMember(GetOrgMemberRequest)             returns (GetOrgMemberResponse) {}
  rpc ListOrgMembers(ListOrgMembersRequest)         returns (ListOrgMembersResponse) {}
}

message CreateOrganizationRequest {
  string app              = 1;
  string name             = 2;
  string logo_url         = 3;
  string address          = 4;
  string metadata         = 5;
  string admin_email      = 6;
  string admin_first_name = 7;
  string admin_last_name  = 8;
}
message CreateOrganizationResponse {
  OrganizationMessage organization = 1;
}

message UpdateOrganizationRequest {
  string id       = 1;
  string name     = 2;
  string logo_url = 3;
  string address  = 4;
  string metadata = 5;
}
message UpdateOrganizationResponse {
  OrganizationMessage organization = 1;
}

message DeleteOrganizationRequest {
  string id = 1;
}
message DeleteOrganizationResponse {
  OrganizationMessage organization = 1;
}

message GetOrganizationRequest {
  string id = 1;
}
message GetOrganizationResponse {
  OrganizationMessage organization = 1;
}

message ListOrganizationsRequest {
  PaginationRequest pagination = 1;
}
message ListOrganizationsResponse {
  repeated OrganizationMessage organizations = 1;
  PaginationResponse           pagination    = 2;
}

message CreateOrgRoleRequest {
  string org_id      = 1;
  string name        = 2;
  string description = 3;
}
message CreateOrgRoleResponse {
  OrgRoleMessage role = 1;
}

message UpdateOrgRoleRequest {
  string org_id      = 1;
  string role_id     = 2;
  string name        = 3;
  string description = 4;
}
message UpdateOrgRoleResponse {
  OrgRoleMessage role = 1;
}

message DeleteOrgRoleRequest {
  string org_id  = 1;
  string role_id = 2;
}
message DeleteOrgRoleResponse {
  OrgRoleMessage role = 1;
}

message GetOrgRoleRequest {
  string org_id  = 1;
  string role_id = 2;
}
message GetOrgRoleResponse {
  OrgRoleMessage role = 1;
}

message ListOrgRolesRequest {
  string            org_id     = 1;
  PaginationRequest pagination = 2;
}
message ListOrgRolesResponse {
  repeated OrgRoleMessage roles      = 1;
  PaginationResponse      pagination = 2;
}

message CreateOrgMemberRequest {
  string org_id          = 1;
  string user_id         = 2;
  string role_id         = 3;
  string job_title       = 4;
  bool   is_main_contact = 5;
}
message CreateOrgMemberResponse {
  OrgMemberMessage member = 1;
}

message UpdateOrgMemberRequest {
  string org_id          = 1;
  string member_id       = 2;
  string role_id         = 3;
  string job_title       = 4;
  bool   is_main_contact = 5;
}
message UpdateOrgMemberResponse {
  OrgMemberMessage member = 1;
}

message DeleteOrgMemberRequest {
  string org_id     = 1;
  string member_id  = 2;
}
message DeleteOrgMemberResponse {
  OrgMemberMessage member = 1;
}

message GetOrgMemberRequest {
  string org_id    = 1;
  string member_id = 2;
}
message GetOrgMemberResponse {
  OrgMemberMessage member = 1;
}

message ListOrgMembersRequest {
  string            org_id     = 1;
  PaginationRequest pagination = 2;
}
message ListOrgMembersResponse {
  repeated OrgMemberMessage members    = 1;
  PaginationResponse        pagination = 2;
}
```

---

### FeatureFlagService

Feature flags are created and deleted via DB migrations only. Write RPCs (update, org overrides) require: JWT + `is_internal`. `IsFeatureEnabled` requires: JWT only.

```proto
message FeatureFlagMessage {
  string          id             = 1;
  string          name           = 2;
  string          description    = 3;
  bool            enabled        = 4;
  int32           org_percentage = 5;
  repeated string org_ids        = 6; // orgs explicitly enabled
  string          created_at     = 7;
  string          updated_at     = 8;
}

service FeatureFlagService {
  // JWT + is_internal
  rpc UpdateFeatureFlag(UpdateFeatureFlagRequest)           returns (UpdateFeatureFlagResponse) {}
  rpc GetFeatureFlag(GetFeatureFlagRequest)                 returns (GetFeatureFlagResponse) {}
  rpc ListFeatureFlags(ListFeatureFlagsRequest)             returns (ListFeatureFlagsResponse) {}
  rpc AddFeatureFlagOrgs(AddFeatureFlagOrgsRequest)         returns (AddFeatureFlagOrgsResponse) {}
  rpc RemoveFeatureFlagOrgs(RemoveFeatureFlagOrgsRequest)   returns (RemoveFeatureFlagOrgsResponse) {}

  // JWT only — called by any service to check access
  rpc IsFeatureEnabled(IsFeatureEnabledRequest) returns (IsFeatureEnabledResponse) {}
}

message UpdateFeatureFlagRequest {
  string id             = 1;
  string description    = 2;
  bool   enabled        = 3;
  int32  org_percentage = 4;
}
message UpdateFeatureFlagResponse {
  FeatureFlagMessage feature_flag = 1;
}

message GetFeatureFlagRequest {
  string id = 1;
}
message GetFeatureFlagResponse {
  FeatureFlagMessage feature_flag = 1;
}

message ListFeatureFlagsRequest {
  PaginationRequest pagination = 1;
}
message ListFeatureFlagsResponse {
  repeated FeatureFlagMessage feature_flags = 1;
  PaginationResponse          pagination    = 2;
}

message AddFeatureFlagOrgsRequest {
  string          feature_flag_id = 1;
  repeated string org_ids         = 2;
}
message AddFeatureFlagOrgsResponse {
  FeatureFlagMessage feature_flag = 1;
}

message RemoveFeatureFlagOrgsRequest {
  string          feature_flag_id = 1;
  repeated string org_ids         = 2;
}
message RemoveFeatureFlagOrgsResponse {
  FeatureFlagMessage feature_flag = 1;
}

message IsFeatureEnabledRequest {
  string name   = 1; // feature flag slug
  string org_id = 2;
}
message IsFeatureEnabledResponse {
  bool enabled = 1;
}
```

**Evaluation order for `IsFeatureEnabled`:**

1. Flag not found or `deleted_at IS NOT NULL` → `false`
2. `enabled == false` → `false` (global kill-switch overrides everything)
3. `org_id` present in `feature_flag_orgs` → `true` (explicit allowlist)
4. `org_percentage > 0` → deterministic: `hash(feature_flag_id + org_id) % 100 < org_percentage` → `true`/`false`
5. Default → `false`

---

### OrgConfigService

Write RPCs require: JWT + `is_internal`. Read RPCs require: JWT (caller's org only — enforced by checking `org_id` against JWT subject's org membership).

`config_keys` is managed exclusively via DB migrations — there are no API endpoints for it.

```proto
// key is the config_keys.name slug — the usecase resolves it to key_id (config_keys.id) before DB writes.
message OrgConfigMessage {
  string id         = 1;
  string org_id     = 2;
  string key        = 3; // config_keys.name (human-readable slug)
  string value      = 4;
  string created_at = 5;
  string updated_at = 6;
}

service OrgConfigService {
  // JWT + is_internal
  rpc SetOrgConfig(SetOrgConfigRequest)       returns (SetOrgConfigResponse) {}
  rpc DeleteOrgConfig(DeleteOrgConfigRequest) returns (DeleteOrgConfigResponse) {}

  // JWT (own org)
  rpc GetOrgConfig(GetOrgConfigRequest)       returns (GetOrgConfigResponse) {}
  rpc ListOrgConfigs(ListOrgConfigsRequest)   returns (ListOrgConfigsResponse) {}
}

// Upsert: creates if key absent, updates if key exists. Fails if key is not registered in config_keys.
message SetOrgConfigRequest {
  string org_id = 1;
  string key    = 2;
  string value  = 3;
}
message SetOrgConfigResponse {
  OrgConfigMessage config = 1;
}

message DeleteOrgConfigRequest {
  string org_id = 1;
  string key    = 2;
}
message DeleteOrgConfigResponse {
  OrgConfigMessage config = 1;
}

message GetOrgConfigRequest {
  string org_id = 1;
  string key    = 2;
}
message GetOrgConfigResponse {
  OrgConfigMessage config = 1;
}

message ListOrgConfigsRequest {
  string            org_id     = 1;
  PaginationRequest pagination = 2;
}
message ListOrgConfigsResponse {
  repeated OrgConfigMessage configs    = 1;
  PaginationResponse        pagination = 2;
}
```

---

### HealthService

Public.

```proto
service HealthService {
  rpc Check(HealthCheckRequest) returns (HealthCheckResponse) {}
}

message HealthCheckRequest {
  string type = 1; // optional
}
message HealthCheckResponse {
  string status = 1;
}
```

---

## Auth Middleware

### JWT token format

```
Authorization: Bearer <jwt>
```

**JWT payload:**
```go
type JWTClaims struct {
    IsInternal bool `json:"is_internal"`
    jwt.RegisteredClaims  // Subject = user_id, ID = jti
}
```

- Access TTL: env var `JWT_ACCESS_TTL` (default `15m`)
- Refresh TTL: env var `JWT_REFRESH_TTL` (default `7d`)
- Algorithm: HS256 (env var: `JWT_SECRET`)

### Interceptor levels

| Interceptor                        | Requirement                                                                   |
|------------------------------------|-------------------------------------------------------------------------------|
| (none / public procedures)         | No token needed                                                               |
| `NewAuthWithPublicProcedures`      | Valid JWT, user exists, not locked/deleted                                    |
| `NewRequireInternal`               | Above + `claims.IsInternal == true` (read from JWT, no DB lookup)             |
| `NewRequireInternalRole(roleName)` | Above + user has named role in `internal_role_users` (DB lookup)              |

### Rate limiting

- **80 requests per 20 seconds** per IP
- Redis-backed (distributed)
- Returns ConnectRPC `ResourceExhausted` status on breach

---

## Pagination

Reusable messages defined at package scope. All list RPCs embed them as nested fields.

```proto
// Embed in every ListXxxRequest
message PaginationRequest {
  int32  skip   = 1; // numeric offset, default 0
  int32  page   = 2; // 1-based page number, alternative to skip
  int32  limit  = 3; // page size, default 50
  string offset = 4; // opaque cursor for cursor-based pagination
}

// Embed in every ListXxxResponse
message PaginationResponse {
  int32  total  = 1; // total matching rows
  int32  skip   = 2; // effective skip used
  int32  limit  = 3; // effective limit used
  string offset = 4; // cursor pointing to the next page (empty = no more pages)
}
```

---

## Key Business Rules

1. **Soft deletes only** — never `DELETE` from any table. Set `deleted_at = now()`.

2. **Unique email** — email is the login identifier and must be unique.

3. **Optimistic locking** — `version` increments on every update. Check before write to detect conflicts.

4. **One user per org** — `UNIQUE(user_id, org_id)` on `org_members`.

5. **System roles** — `org_roles.is_system = true` and `internal_roles.is_system = true` cannot be deleted.

6. **Password flow** — `change_pass_required = true` by default. User must change password on first login.

7. **Email verification** — base64-encoded code sent on email registration. User stays `activated=false` until verified.

8. **Refresh tokens** — identified by `refresh_token_id` in DB. One token per login session. Deleted on logout.

9. **Audit trail** — every write sets `created_by_id` / `updated_by_id` from the JWT `Subject` claim (user_id).

10. **Permissions are seeded** — `permissions` (for org users) and `internal_permissions` (for internal users) are populated by versioned migration scripts only. Clients cannot create/delete permissions. `internal_roles_on_permissions` references `internal_permissions`; `org_roles_on_permissions` references `permissions`.

11. **Event publishing** — after user registration and password changes, publish events for other services (email/SMS notifications).

12. **Feature flag names are immutable** — `name` (slug) cannot be changed after creation; it is the stable key other services reference. Feature flags are created and deleted exclusively via DB migrations.

13. **Feature flag `enabled=false` is a global kill-switch** — it overrides both `org_percentage` and explicit `org_ids`. Disabling a flag instantly cuts off all orgs.

14. **Percentage rollout is deterministic** — `hash(feature_flag_id + org_id) % 100 < org_percentage` ensures the same org always gets the same result across calls with no extra storage.

15. **Org config keys are per-org unique** — `UNIQUE(org_id, key_id)` enforced at DB level. `SetOrgConfig` is an upsert; callers do not need to know whether the key exists.

16. **Org config values are opaque strings** — the service stores and returns `value` as-is. Callers that need structured data must serialize (e.g. JSON) before writing and deserialize after reading.

17. **Config keys must be registered before use** — `org_configs.key_id` is a FK to `config_keys.id`. Callers pass the `name` slug; the usecase resolves it to `key_id`. `SetOrgConfig` with an unregistered key name returns `NOT_FOUND`. Keys are managed exclusively via DB migrations, not via API.

18. **Config key names are immutable** — `name` is the stable slug referenced by `org_configs`; changes require a new migration. To rename, add the new key in one migration, migrate data, then drop the old key in a later migration (expand-contract).
