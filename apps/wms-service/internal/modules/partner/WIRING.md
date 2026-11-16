# Partner Module Wiring Guide

Instructions for wiring the partner module into `cmd/api/main.go` and `cmd/api/auth.go`.

## 1. auth.go — add procedure rules

Add these entries to the `proceduleRules` map in `cmd/api/auth.go`:

```go
// PartnerService — any authenticated user
wmsv1connect.PartnerServiceListPartnersProcedure:   {},
wmsv1connect.PartnerServiceGetPartnerProcedure:     {},
wmsv1connect.PartnerServiceCreatePartnerProcedure:  {},
wmsv1connect.PartnerServiceUpdatePartnerProcedure:  {},
wmsv1connect.PartnerServiceDeletePartnerProcedure:  {},
wmsv1connect.PartnerServiceExportPartnersProcedure: {},
```

## 2. main.go — wire handler

Add the following imports (if not already present):

```go
attachmentrepo  "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/attachments/repository"
counterrepo     "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/counter/repository"
counterusecase  "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/counter/usecase"
partnerrepo     "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/partner/repository"
partnertransport "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/partner/transport"
partnerusecase  "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/partner/usecase"
```

Add the following after the existing handler wiring (requires a `database.Pool` named `pool`, a
`*counterusecase.Command` named `counterCmd`, and an attachment repo — see below):

```go
// Shared dependencies (wire once, reuse across modules)
attachmentRepo := attachmentrepo.NewPostgres()
cRepo          := counterrepo.NewPostgres(pool)
counterCmd     := counterusecase.NewCommand(pool, cRepo)

// PartnerService
partnerRepo     := partnerrepo.NewPostgres(pool)
partnerCmd      := partnerusecase.NewCommand(pool, partnerRepo, counterCmd, attachmentRepo)
partnerQry      := partnerusecase.NewQuery(pool, partnerdb.New(), attachRepo)
partnerHandler  := partnertransport.NewHandler(partnerCmd, partnerQry, attachmentRepo, pool)

path, svc = wmsv1connect.NewPartnerServiceHandler(partnerHandler, opts...)
mux.Handle(path, svc)
```

> `counterCmd` and `attachmentRepo` are shared with other modules (product_group, etc.) — instantiate
> each once and reuse. If they are already wired in main.go, remove the duplicate declarations above.
> The `partnerHandler` receives `attachmentRepo` and `pool` (as `database.DB`) so `GetPartner` can
> fetch attachments inline.
