# Checking Module — Wiring Guide

Wire the `CheckingService` into `cmd/api/auth.go` and `cmd/api/main.go`.

## 1. auth.go — add to `proceduleRules`

```go
// CheckingService
wmsv1connect.CheckingServiceRegisterDriverProcedure:  nil, // PUBLIC — no auth required
wmsv1connect.CheckingServiceListCheckingsProcedure:   {},
wmsv1connect.CheckingServiceGetCheckingProcedure:     {},
wmsv1connect.CheckingServiceCreateCheckingProcedure:  {},
wmsv1connect.CheckingServiceUpdateCheckingProcedure:  {},
wmsv1connect.CheckingServiceDeleteCheckingProcedure:  {},
wmsv1connect.CheckingServiceExportCheckingsProcedure: {},
```

## 2. main.go — instantiate and register

```go
import (
    checkingrepo    "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/checking/repository"
    checkingusecase "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/checking/usecase"
    checkingtransport "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/checking/transport"
)

// --- after attaching counter / attachments repos ---

checkingRepo := checkingrepo.NewPostgres(pool)
checkingCmd  := checkingusecase.NewCommand(pool, checkingRepo, counterCmd, attachCmd)
checkingQry  := checkingusecase.NewQuery(pool, checkdb.New())
checkingHandler := checkingtransport.NewHandler(checkingCmd, checkingQry)

path, handler := wmsv1connect.NewCheckingServiceHandler(checkingHandler, authOpt)
mux.Handle(path, handler)
```

> `counterCmd` and `attachCmd` are the already-constructed `*counterusecase.Command` and
> `*attachusecase.Command` instances. `authOpt` is the result of `buildAuthInterceptor(...)`.
