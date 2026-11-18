-- name: GetUnitLoadByID :one
SELECT id, org_id, code, status, items, created_at, updated_at, deleted_at, version, created_by_id, updated_by_id
FROM unit_loads
WHERE id = @id
  AND deleted_at IS NULL
LIMIT 1;

-- name: GetUnitLoadByIDForUpdate :one
SELECT id, org_id, code, status, items, created_at, updated_at, deleted_at, version, created_by_id, updated_by_id
FROM unit_loads
WHERE id = @id
  AND deleted_at IS NULL
LIMIT 1
FOR UPDATE;

-- name: InsertUnitLoad :one
INSERT INTO unit_loads (id, org_id, code, status, items, created_by_id, updated_by_id, deleted_at)
VALUES (@id, @org_id, @code, @status, @items, @created_by_id, @updated_by_id, @deleted_at)
ON CONFLICT (id) DO UPDATE
SET org_id        = EXCLUDED.org_id,
    code          = EXCLUDED.code,
    status        = EXCLUDED.status,
    items         = EXCLUDED.items,
    updated_at    = now(),
    updated_by_id = EXCLUDED.updated_by_id,
    version       = unit_loads.version + 1,
    deleted_at    = EXCLUDED.deleted_at
RETURNING
    id, org_id, code, status, items, created_at, updated_at, deleted_at, version, created_by_id, updated_by_id;

-- name: UpdateUnitLoad :one
-- Optimistic-lock compare-and-swap: only updates when the caller's expected
-- version still matches. A version mismatch updates zero rows (sqlc returns
-- nil), which the repo translates into a conflict error to retry.
UPDATE unit_loads
SET status        = @status,
    items         = @items,
    updated_at    = @updated_at,
    updated_by_id = @updated_by_id,
    deleted_at    = @deleted_at,
    version       = version + 1
WHERE id = @id
  AND version = @version
RETURNING
    id, org_id, code, status, items, created_at, updated_at, deleted_at, version, created_by_id, updated_by_id;

-- name: SoftDeleteUnitLoad :one
UPDATE unit_loads
SET deleted_at    = @deleted_at,
    updated_at    = @updated_at,
    updated_by_id = @updated_by_id,
    version       = version + 1
WHERE id = @id
  AND version = @version
RETURNING
    id, org_id, code, status, items, created_at, updated_at, deleted_at, version, created_by_id, updated_by_id;

-- name: ListUnitLoads :many
SELECT id, org_id, code, status, items, created_at, updated_at, deleted_at, version, created_by_id, updated_by_id
FROM unit_loads
WHERE org_id = @org_id
  AND deleted_at IS NULL
  AND code ILIKE '%' || @search || '%' -- :if @search
  AND status = @status -- :if @status
ORDER BY created_at DESC
LIMIT @limit_val OFFSET @offset_val;

-- name: CountUnitLoads :one
SELECT COUNT(*) AS count
FROM unit_loads
WHERE org_id = @org_id
  AND deleted_at IS NULL
  AND code ILIKE '%' || @search || '%' -- :if @search
  AND status = @status -- :if @status
;
