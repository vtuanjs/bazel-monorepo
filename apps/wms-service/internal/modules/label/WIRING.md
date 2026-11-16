# Label Module — Wiring Guide

## auth.go — add to `proceduleRules`

```go
// LabelService — any authenticated user
wmsv1connect.LabelServiceListLabelsProcedure:   {},
wmsv1connect.LabelServiceGetLabelProcedure:     {},
wmsv1connect.LabelServiceCreateLabelProcedure:  {},
wmsv1connect.LabelServiceUpdateLabelProcedure:  {},
wmsv1connect.LabelServiceDeleteLabelProcedure:  {},
wmsv1connect.LabelServiceExportLabelsProcedure: {},
```

## main.go — imports to add

```go
import (
    labelrepo    "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/label/repository"
    labeltransport "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/label/transport"
    labelusecase "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/label/usecase"
    // counter is already imported for product_group
)
```

## main.go — wiring snippet (after counter is instantiated)

```go
// LabelService
labelRepo := labelrepo.NewPostgres(pool)
labelCmd := labelusecase.NewCommand(pool, labelRepo, counterCmd)
labelQry := labelusecase.NewQuery(pool, labeldb.New())
labelHandler := labeltransport.NewHandler(labelCmd, labelQry)

path, svc = wmsv1connect.NewLabelServiceHandler(labelHandler, opts...)
mux.Handle(path, svc)
```

> Note: `counterCmd` is the `*counterusecase.Command` already wired for ProductGroupService.
> `pool` is the `database.Pool` opened at startup.
