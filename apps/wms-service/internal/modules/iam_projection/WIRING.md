# IAM Projection Module — Wiring Guide

This module is a pure IAM proxy with no database layer. It exposes read-only projections of
IAM data (users, roles, companies/organisations) by forwarding ConnectRPC calls to IAM service.

---

## 1. `auth.go` — `proceduleRules` entries

Add the three new procedures to the `proceduleRules` map in `cmd/api/auth.go`.
All three use `{}` (any authenticated caller; no role restriction):

```go
// IamProjectionService — any authenticated user
wmsv1connect.IamProjectionServiceListUserProjectionsProcedure:   {},
wmsv1connect.IamProjectionServiceListRoleProjectionsProcedure:   {},
wmsv1connect.IamProjectionServiceListCompanyProjectionsProcedure: {},
```

---

## 2. `main.go` — constructing and registering the Handler

### Required IAM connect clients

| Client type | Constructor | Purpose |
|---|---|---|
| `iamv1connect.UserServiceClient` | `iamv1connect.NewUserServiceClient(httpClient, cfg.IAMServiceURL)` | ListUserProjections |
| `iamv1connect.RoleServiceClient` | `iamv1connect.NewRoleServiceClient(httpClient, cfg.IAMServiceURL)` | ListRoleProjections |
| `iamv1connect.OrganizationServiceClient` | `iamv1connect.NewOrganizationServiceClient(httpClient, cfg.IAMServiceURL)` | ListCompanyProjections |

### Import additions

```go
iamprojectiontransport "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/iam_projection/transport"
```

### Snippet for `main.go` (after existing client declarations)

```go
// IAM projection clients (reuse the same http.Client and cfg.IAMServiceURL)
iamUserClient := iamv1connect.NewUserServiceClient(&http.Client{}, cfg.IAMServiceURL)
iamRoleClient := iamv1connect.NewRoleServiceClient(&http.Client{}, cfg.IAMServiceURL)
iamOrgClient  := iamv1connect.NewOrganizationServiceClient(&http.Client{}, cfg.IAMServiceURL)

// IamProjectionService
iamProjectionHandler := iamprojectiontransport.NewHandler(iamUserClient, iamRoleClient, iamOrgClient)
path, svc = wmsv1connect.NewIamProjectionServiceHandler(iamProjectionHandler, opts...)
mux.Handle(path, svc)
```

---

## 3. Authentication notes

- All three RPCs require a valid Bearer token (`{}` in proceduleRules).
- The handler forwards the `Authorization` header to IAM service calls so IAM can
  apply its own access checks without needing the WMS secret.
- No INTERNAL_ADMIN restriction is applied for MVP; any authenticated WMS user can
  query projections.
