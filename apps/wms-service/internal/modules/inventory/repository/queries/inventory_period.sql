-- name: UpsertInventoryPeriod :one
-- Daily closing-stock snapshot, written once/day. Re-running for the same
-- (org_id, item_code, package-hu id, period) overwrites the snapshot.
INSERT INTO inventory_period (
    id, org_id, start_period, end_period, customer_id, customer_code, item_code,
    item_package_hu, period, import_in_period, export_in_period, start_stock, end_stock,
    locations, created_by_id, updated_by_id
) VALUES (
    @id, @org_id, @start_period, @end_period, @customer_id, @customer_code, @item_code,
    @item_package_hu, @period, @import_in_period, @export_in_period, @start_stock, @end_stock,
    @locations, @created_by_id, @updated_by_id
)
ON CONFLICT (org_id, item_code, (item_package_hu ->> 'id'), period) DO UPDATE
SET start_period     = EXCLUDED.start_period,
    end_period       = EXCLUDED.end_period,
    customer_id      = EXCLUDED.customer_id,
    customer_code    = EXCLUDED.customer_code,
    import_in_period = EXCLUDED.import_in_period,
    export_in_period = EXCLUDED.export_in_period,
    start_stock      = EXCLUDED.start_stock,
    end_stock        = EXCLUDED.end_stock,
    locations        = EXCLUDED.locations,
    updated_at       = now(),
    updated_by_id    = EXCLUDED.updated_by_id,
    version          = inventory_period.version + 1
RETURNING id, org_id, start_period, end_period, customer_id, customer_code, item_code,
          item_package_hu, period, import_in_period, export_in_period, start_stock, end_stock,
          locations, created_at, updated_at, created_by_id, updated_by_id, deleted_at, version;
