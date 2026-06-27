# Wiring warehouse_zone into cmd/api

## 1. auth.go — add procedure rules

In `proceduleRules`, add all six WarehouseZone procedures (all require a valid token — any authenticated caller):

```go
// WarehouseZoneService — any authenticated user
wmsv1connect.WarehouseZoneServiceListWarehouseZonesProcedure:   {},
wmsv1connect.WarehouseZoneServiceGetWarehouseZoneProcedure:     {},
wmsv1connect.WarehouseZoneServiceCreateWarehouseZoneProcedure:  {},
wmsv1connect.WarehouseZoneServiceUpdateWarehouseZoneProcedure:  {},
wmsv1connect.WarehouseZoneServiceDeleteWarehouseZoneProcedure:  {},
wmsv1connect.WarehouseZoneServiceExportWarehouseZonesProcedure: {},
```

## 2. main.go — wire and mount

Add imports:

```go
warehousezonerepo      "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/warehouse_zone/repository"
warehousezoneusecase   "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/warehouse_zone/usecase"
warehousezonetransport "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/warehouse_zone/transport"
```

Wire the dependencies (after the DB / counter setup, same pattern as product_group):

```go
// WarehouseZoneService
warehouseZoneRepo    := warehousezonerepo.NewPostgres(pool)
warehouseZoneCmd     := warehousezoneusecase.NewCommand(pool, warehouseZoneRepo, counterCmd)
warehouseZoneQry     := warehousezoneusecase.NewQuery(pool)
warehouseZoneHandler := warehousezonetransport.NewHandler(warehouseZoneCmd, warehouseZoneQry)

path, svc = wmsv1connect.NewWarehouseZoneServiceHandler(warehouseZoneHandler, opts...)
mux.Handle(path, svc)
```

Where `pool` is `database.Pool` and `counterCmd` is `*counterusecase.Command`.
