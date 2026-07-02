-- name: InsertInventoryTrans :one
-- Idempotent ledger write: a duplicate (org_id, transaction_id) is a no-op and
-- returns zero rows (raw ErrNoRows), which the repo swallows.
INSERT INTO inventory_trans (
    id, org_id, inventory_id, weight, volume, item_received_date, batch_no,
    customer_id, customer_code, item_code, item_package_hu, item_production_date,
    item_expiry_date, location_id, location_code, quantity, type, ref_id, ref_code,
    transaction_id, rfids, pick_package_hu_id, pick_quantity, lot_no,
    created_by_id, updated_by_id
) VALUES (
    @id, @org_id, @inventory_id, @weight, @volume, @item_received_date, @batch_no,
    @customer_id, @customer_code, @item_code, @item_package_hu, @item_production_date,
    @item_expiry_date, @location_id, @location_code, @quantity, @type, @ref_id, @ref_code,
    @transaction_id, @rfids, @pick_package_hu_id, @pick_quantity, @lot_no,
    @created_by_id, @updated_by_id
)
ON CONFLICT (org_id, transaction_id) DO NOTHING
RETURNING id, org_id, inventory_id, quantity, type, transaction_id, location_id, location_code,
          item_code, item_expiry_date, created_at, version;

-- name: InventoryTransExists :one
-- Reports whether a ledger entry with this idempotency key already exists, used
-- to tell a genuine over-draw apart from an idempotent replay before any write.
SELECT EXISTS (
    SELECT 1 FROM inventory_trans
    WHERE org_id = @org_id AND transaction_id = @transaction_id
) AS exists;

-- name: SumTransByLocation :many
-- Per-location on-hand for one item, reconstructed from the ledger (FEFO order).
SELECT location_id,
       location_code,
       inventory_id,
       batch_no,
       lot_no,
       item_expiry_date,
       item_received_date,
       COALESCE(SUM(quantity), 0)::numeric AS on_hand
FROM inventory_trans
WHERE org_id = @org_id
  AND deleted_at IS NULL
  AND item_code = @item_code::text
  AND (item_package_hu ->> 'id') = @package_hu_id::text
GROUP BY location_id, location_code, inventory_id, batch_no, lot_no, item_expiry_date, item_received_date
HAVING COALESCE(SUM(quantity), 0) > 0
ORDER BY item_expiry_date ASC NULLS LAST, item_received_date ASC NULLS LAST;

-- name: SumTransTotal :one
-- Total on-hand for one item, reconstructed from the ledger.
SELECT COALESCE(SUM(quantity), 0)::numeric AS on_hand
FROM inventory_trans
WHERE org_id = @org_id
  AND deleted_at IS NULL
  AND item_code = @item_code::text
  AND (item_package_hu ->> 'id') = @package_hu_id::text;

-- name: RecommendPickupLocations :many
-- Pick-location recommendation for one item: per-location on-hand joined with
-- its zone, FEFO-ordered.
SELECT t.inventory_id,
       t.location_id,
       t.location_code,
       wz.id   AS zone_id,
       wz.code AS zone_code,
       t.batch_no,
       t.lot_no,
       t.item_expiry_date,
       COALESCE(SUM(t.quantity), 0)::numeric AS on_hand
FROM inventory_trans t
JOIN warehouse_locations wl ON wl.id = t.location_id AND wl.deleted_at IS NULL
JOIN warehouse_zones wz ON wz.id = wl.warehouse_zone_id AND wz.deleted_at IS NULL
WHERE t.org_id = @org_id
  AND t.deleted_at IS NULL
  AND t.item_code = @item_code::text
  AND (t.item_package_hu ->> 'id') = @package_hu_id::text
  AND t.location_code = @location_code -- :if @location_code
GROUP BY t.inventory_id, t.location_id, t.location_code, wz.id, wz.code, t.batch_no, t.lot_no, t.item_expiry_date
HAVING COALESCE(SUM(t.quantity), 0) > 0
ORDER BY t.item_expiry_date ASC NULLS LAST;

-- name: RecommendZoneLocations :many
-- Locations within a zone with their current on-hand for one item (0 when empty).
SELECT wl.id   AS location_id,
       wl.code AS location_code,
       COALESCE(s.on_hand, 0)::numeric AS available
FROM warehouse_locations wl
LEFT JOIN (
    SELECT it.location_id, COALESCE(SUM(it.quantity), 0) AS on_hand
    FROM inventory_trans it
    WHERE it.org_id = @org_id
      AND it.deleted_at IS NULL
      AND it.item_code = @item_code::text
      AND (it.item_package_hu ->> 'id') = @package_hu_id::text
    GROUP BY it.location_id
) s ON s.location_id = wl.id
WHERE wl.org_id = @org_id
  AND wl.warehouse_zone_id = @zone_id
  AND wl.deleted_at IS NULL
ORDER BY available DESC, wl.code ASC;
