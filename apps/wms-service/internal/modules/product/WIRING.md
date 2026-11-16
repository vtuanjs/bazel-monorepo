# Product Module Wiring

Add the following to wire the product module into the wms-service API.

## 1. `cmd/api/auth.go` -- procedure rules

Import is already present (`wmsv1connect`). Add these entries to the `proceduleRules` map:

```go
// ProductService -- any authenticated user
wmsv1connect.ProductServiceListProductsProcedure:       {},
wmsv1connect.ProductServiceGetProductProcedure:         {},
wmsv1connect.ProductServiceGetProductByDetailProcedure: {},
wmsv1connect.ProductServiceExportProductsProcedure:     {},
```

## 2. `cmd/api/main.go` -- handler instantiation and mux registration

### Import to add

```go
producttransport "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/product/transport"
```

### Handler instantiation (after `warehouseHandler` and before `mux := http.NewServeMux()`)

```go
// ProductService
productHandler := producttransport.NewHandler(productCmd, productQry)
```

Where `db` is the `database.Pool` (pgxpool) used by other handlers.

### Mux registration (after the WarehouseService block)

```go
// ProductService
path, svc = wmsv1connect.NewProductServiceHandler(productHandler, opts...)
mux.Handle(path, svc)
```
