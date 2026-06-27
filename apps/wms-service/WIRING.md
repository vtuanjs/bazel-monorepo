# Point Module Wiring Guide

Instructions for wiring the point module into `cmd/api/main.go` and `cmd/api/auth.go`.

## 1. auth.go — add procedure rules

Add these entries to the `proceduleRules` map in `cmd/api/auth.go`:

```go
// PointService — any authenticated user
wmsv1connect.PointServiceListPointsProcedure:   {},
wmsv1connect.PointServiceGetPointProcedure:     {},
wmsv1connect.PointServiceCreatePointProcedure:  {},
wmsv1connect.PointServiceUpdatePointProcedure:  {},
wmsv1connect.PointServiceDeletePointProcedure:  {},
wmsv1connect.PointServiceExportPointsProcedure: {},
```

## 2. main.go — wire handler

Add the following imports:

```go
pointrepo    "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/point/repository"
pointtransport "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/point/transport"
pointusecase  "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/point/usecase"
counterusecase "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/counter/usecase"
```

Add the following after the existing handler wiring (requires a `database.Pool` named `pool` and a
`*counterusecase.Command` named `counterCmd`):

```go
// PointService
pointRepo    := pointrepo.NewPostgres(pool)
pointCmd     := pointusecase.NewCommand(pool, pointRepo, counterCmd)
pointQry     := pointusecase.NewQuery(pool)
pointHandler := pointtransport.NewHandler(pointCmd, pointQry)

path, svc = wmsv1connect.NewPointServiceHandler(pointHandler, opts...)
mux.Handle(path, svc)
```

> The counter module's `Command` must already be constructed before point (it is shared with
> other modules like product_group).
