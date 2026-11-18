-- name: GetMetadataByID :one
SELECT * FROM metadata WHERE id = @id AND org_id = @org_id AND deleted_at IS NULL;

-- name: InsertMetadata :one
INSERT INTO metadata (id, org_id, vi, en, type, system, abr, priority, "group", no, extra, created_by_id, updated_by_id)
VALUES (@id, @org_id, @vi, @en, @type, @system, @abr, @priority, @group_name, @no, @extra, @created_by_id, @updated_by_id)
RETURNING *;

-- InsertSystemMetadata seeds a system row. ON CONFLICT DO NOTHING makes
-- ResyncMetadata idempotent: re-running it leaves existing rows untouched.
-- name: InsertSystemMetadata :one
INSERT INTO metadata (id, org_id, vi, en, type, system, abr, priority, "group", no, created_by_id, updated_by_id)
VALUES (@id, @org_id, @vi, @en, @type, TRUE, @abr, @priority, @group_name, @no, @created_by_id, @updated_by_id)
ON CONFLICT DO NOTHING
RETURNING *;

-- name: UpdateMetadata :one
UPDATE metadata
SET vi = @vi, en = @en, abr = @abr, priority = @priority, "group" = @group_name, extra = @extra,
    updated_by_id = @updated_by_id, updated_at = @updated_at, version = @new_version
WHERE id = @id AND org_id = @org_id AND version = @version AND deleted_at IS NULL
RETURNING *;

-- name: DeleteMetadata :one
UPDATE metadata
SET deleted_at = @deleted_at, updated_by_id = @updated_by_id, updated_at = @updated_at, version = @new_version
WHERE id = @id AND org_id = @org_id AND version = @version AND deleted_at IS NULL
RETURNING *;

-- name: ListMetadata :many
SELECT * FROM metadata
WHERE org_id = @org_id AND deleted_at IS NULL
  AND type = @type -- :if @type
  AND (vi ILIKE '%' || @search || '%' OR en ILIKE '%' || @search || '%') -- :if @search
ORDER BY no ASC, created_at DESC
LIMIT @lmt OFFSET @off;

-- name: CountMetadata :one
SELECT COUNT(*) FROM metadata
WHERE org_id = @org_id AND deleted_at IS NULL
  AND type = @type -- :if @type
  AND (vi ILIKE '%' || @search || '%' OR en ILIKE '%' || @search || '%') -- :if @search
;

-- AllMetadata is the unpaged variant used to populate dropdowns.
-- name: AllMetadata :many
SELECT * FROM metadata
WHERE org_id = @org_id AND deleted_at IS NULL
  AND type = @type -- :if @type
  AND (vi ILIKE '%' || @search || '%' OR en ILIKE '%' || @search || '%') -- :if @search
ORDER BY no ASC, created_at DESC;

-- CountProductsUsingUom reports how many products reference a unit-of-measure
-- entry by name. This replaces the legacy PRODUCT_CHECK_METADATA broker call
-- (metadata read repository -> WMS_BROKER -> product service).
--
-- Cross-module read by design: entity modules never import another module's
-- repository, they issue their own query (see go-code-style.md).
--
-- Scope note: `products.uom` is the only metadata reference the current
-- products table carries. Once product gains ProductType/WarehouseType
-- reference columns (06-oms-tms-merge-plan.md §3.1), widen this query to
-- cover them.
-- name: CountProductsUsingUom :one
SELECT COUNT(*) FROM products
WHERE org_id = @org_id AND deleted_at IS NULL AND uom = @uom;
