-- name: SaveProduct :one
INSERT INTO products (id, org_id, name, code, sku, barcode, product_type, storage_type, uom, weight, additional_uoms, combo_items, created_by_id, updated_by_id)
VALUES (@id, @org_id, @name, @code, @sku, @barcode, @product_type, @storage_type, @uom, @weight, @additional_uoms, @combo_items, @created_by_id, @updated_by_id)
ON CONFLICT (id) DO UPDATE
  SET name = EXCLUDED.name, code = EXCLUDED.code, sku = EXCLUDED.sku, barcode = EXCLUDED.barcode,
      product_type = EXCLUDED.product_type, storage_type = EXCLUDED.storage_type, uom = EXCLUDED.uom,
      weight = EXCLUDED.weight, additional_uoms = EXCLUDED.additional_uoms, combo_items = EXCLUDED.combo_items,
      updated_by_id = EXCLUDED.updated_by_id, updated_at = NOW(), version = products.version + 1
RETURNING *;

-- name: GetProductByID :one
SELECT * FROM products WHERE id = @id AND org_id = @org_id AND deleted_at IS NULL;

-- name: ListProducts :many
SELECT * FROM products
WHERE org_id = @org_id AND deleted_at IS NULL
  AND (name ILIKE '%' || @search || '%' OR code ILIKE '%' || @search || '%' OR sku ILIKE '%' || @search || '%') -- :if @search
ORDER BY created_at DESC
LIMIT @lmt OFFSET @off;

-- name: GetProductBySkuOrBarcode :one
-- Most recent live product whose SKU or barcode matches exactly; an empty
-- (NULL) sku/barcode never matches.
SELECT * FROM products
WHERE org_id = @org_id AND deleted_at IS NULL
  AND (sku = sqlc.narg(sku)::text OR barcode = sqlc.narg(barcode)::text)
ORDER BY created_at DESC
LIMIT 1;

-- name: CountProducts :one
SELECT COUNT(*) FROM products
WHERE org_id = @org_id AND deleted_at IS NULL
  AND (name ILIKE '%' || @search || '%' OR code ILIKE '%' || @search || '%' OR sku ILIKE '%' || @search || '%') -- :if @search
;
