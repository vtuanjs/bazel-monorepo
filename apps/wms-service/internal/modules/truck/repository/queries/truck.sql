-- name: GetTruckByID :one
SELECT * FROM trucks WHERE id = @id AND org_id = @org_id AND deleted_at IS NULL;

-- name: InsertTruck :one
INSERT INTO trucks (
    id, org_id, code,
    truck_plate, truck_type, trailer_type, brand, truck_model, manufacture_date,
    color, engine_number, chassis_number, gps_provider,
    registration_capacity, registration_number, registration_expiry_date,
    subsidized_effective_date,
    capacity_by_ton, capacity_by_cbm, cargo_length, support_fuel,
    status,
    operation_party, physical_insurance_no, physical_insurance_expiry, bank_expiry,
    driver, vehicle, additional, attachment,
    created_by_id, updated_by_id
)
VALUES (
    @id, @org_id, @code,
    @truck_plate, @truck_type, @trailer_type, @brand, @truck_model, @manufacture_date,
    @color, @engine_number, @chassis_number, @gps_provider,
    @registration_capacity, @registration_number, @registration_expiry_date,
    @subsidized_effective_date,
    @capacity_by_ton, @capacity_by_cbm, @cargo_length, @support_fuel,
    @status,
    @operation_party, @physical_insurance_no, @physical_insurance_expiry, @bank_expiry,
    @driver, @vehicle, @additional, @attachment,
    @created_by_id, @updated_by_id
)
RETURNING *;

-- UpdateTruck is the version-guarded CAS write. `code` and `org_id` are never
-- reassigned, so they stay out of the SET list.
-- name: UpdateTruck :one
UPDATE trucks
SET truck_plate               = @truck_plate,
    truck_type                = @truck_type,
    trailer_type              = @trailer_type,
    brand                     = @brand,
    truck_model               = @truck_model,
    manufacture_date          = @manufacture_date,
    color                     = @color,
    engine_number             = @engine_number,
    chassis_number            = @chassis_number,
    gps_provider              = @gps_provider,
    registration_capacity     = @registration_capacity,
    registration_number       = @registration_number,
    registration_expiry_date  = @registration_expiry_date,
    subsidized_effective_date = @subsidized_effective_date,
    capacity_by_ton           = @capacity_by_ton,
    capacity_by_cbm           = @capacity_by_cbm,
    cargo_length              = @cargo_length,
    support_fuel              = @support_fuel,
    status                    = @status,
    operation_party           = @operation_party,
    physical_insurance_no     = @physical_insurance_no,
    physical_insurance_expiry = @physical_insurance_expiry,
    bank_expiry               = @bank_expiry,
    driver                    = @driver,
    vehicle                   = @vehicle,
    additional                = @additional,
    attachment                = @attachment,
    updated_by_id             = @updated_by_id,
    updated_at                = @updated_at,
    version                   = @new_version
WHERE id = @id AND org_id = @org_id AND version = @version AND deleted_at IS NULL
RETURNING *;

-- name: DeleteTruck :one
UPDATE trucks
SET deleted_at    = @deleted_at,
    updated_by_id = @updated_by_id,
    updated_at    = @updated_at,
    version       = @new_version
WHERE id = @id AND org_id = @org_id AND version = @version AND deleted_at IS NULL
RETURNING *;

-- ListTrucks mirrors the legacy TruckReadRepository.list filter set. The array
-- params degrade to "no filter" when empty or NULL (hence the COALESCE around
-- CARDINALITY), so they need no -- :if guard.
-- name: ListTrucks :many
SELECT * FROM trucks
WHERE org_id = @org_id AND deleted_at IS NULL
  AND truck_type = @truck_type -- :if @truck_type
  AND (COALESCE(CARDINALITY(@truck_types::text[]), 0) = 0 OR truck_type::text = ANY(@truck_types::text[]))
  AND trailer_type = @trailer_type -- :if @trailer_type
  AND status = @status -- :if @status
  AND (COALESCE(CARDINALITY(@ignore_ids::text[]), 0) = 0 OR id <> ALL(@ignore_ids::text[]))
  AND capacity_by_ton >= @capacity_min -- :if @capacity_min
  AND capacity_by_ton <= @capacity_max -- :if @capacity_max
  AND capacity_by_cbm >= @cbm_min -- :if @cbm_min
  AND capacity_by_cbm <= @cbm_max -- :if @cbm_max
  AND registration_expiry_date >= @registration_expiry_from -- :if @registration_expiry_from
  AND registration_expiry_date <= @registration_expiry_to -- :if @registration_expiry_to
  AND physical_insurance_expiry >= @insurance_expiry_from -- :if @insurance_expiry_from
  AND physical_insurance_expiry <= @insurance_expiry_to -- :if @insurance_expiry_to
  AND bank_expiry >= @bank_expiry_from -- :if @bank_expiry_from
  AND bank_expiry <= @bank_expiry_to -- :if @bank_expiry_to
  AND created_at >= @created_from -- :if @created_from
  AND created_at <= @created_to -- :if @created_to
  AND (truck_plate ILIKE '%' || @search || '%' OR code ILIKE '%' || @search || '%' OR registration_number ILIKE '%' || @search || '%' OR physical_insurance_no ILIKE '%' || @search || '%' OR operation_party ILIKE '%' || @search || '%') -- :if @search
ORDER BY created_at DESC, id DESC
LIMIT @lmt OFFSET @off;

-- name: CountTrucks :one
SELECT COUNT(*) FROM trucks
WHERE org_id = @org_id AND deleted_at IS NULL
  AND truck_type = @truck_type -- :if @truck_type
  AND (COALESCE(CARDINALITY(@truck_types::text[]), 0) = 0 OR truck_type::text = ANY(@truck_types::text[]))
  AND trailer_type = @trailer_type -- :if @trailer_type
  AND status = @status -- :if @status
  AND (COALESCE(CARDINALITY(@ignore_ids::text[]), 0) = 0 OR id <> ALL(@ignore_ids::text[]))
  AND capacity_by_ton >= @capacity_min -- :if @capacity_min
  AND capacity_by_ton <= @capacity_max -- :if @capacity_max
  AND capacity_by_cbm >= @cbm_min -- :if @cbm_min
  AND capacity_by_cbm <= @cbm_max -- :if @cbm_max
  AND registration_expiry_date >= @registration_expiry_from -- :if @registration_expiry_from
  AND registration_expiry_date <= @registration_expiry_to -- :if @registration_expiry_to
  AND physical_insurance_expiry >= @insurance_expiry_from -- :if @insurance_expiry_from
  AND physical_insurance_expiry <= @insurance_expiry_to -- :if @insurance_expiry_to
  AND bank_expiry >= @bank_expiry_from -- :if @bank_expiry_from
  AND bank_expiry <= @bank_expiry_to -- :if @bank_expiry_to
  AND created_at >= @created_from -- :if @created_from
  AND created_at <= @created_to -- :if @created_to
  AND (truck_plate ILIKE '%' || @search || '%' OR code ILIKE '%' || @search || '%' OR registration_number ILIKE '%' || @search || '%' OR physical_insurance_no ILIKE '%' || @search || '%' OR operation_party ILIKE '%' || @search || '%') -- :if @search
;

-- AllTrucks is the unpaged variant that fills shipment-planning dropdowns.
-- name: AllTrucks :many
SELECT * FROM trucks
WHERE org_id = @org_id AND deleted_at IS NULL
  AND truck_type = @truck_type -- :if @truck_type
  AND (COALESCE(CARDINALITY(@truck_types::text[]), 0) = 0 OR truck_type::text = ANY(@truck_types::text[]))
  AND trailer_type = @trailer_type -- :if @trailer_type
  AND status = @status -- :if @status
  AND (COALESCE(CARDINALITY(@ignore_ids::text[]), 0) = 0 OR id <> ALL(@ignore_ids::text[]))
  AND (truck_plate ILIKE '%' || @search || '%' OR code ILIKE '%' || @search || '%' OR registration_number ILIKE '%' || @search || '%' OR physical_insurance_no ILIKE '%' || @search || '%' OR operation_party ILIKE '%' || @search || '%') -- :if @search
ORDER BY created_at DESC, id DESC;

-- GetTrucksByCodes resolves trucks by business code for the import flow.
-- Legacy GetTrucksByNoQuery restricted the result to ACTIVATED trucks.
-- name: GetTrucksByCodes :many
SELECT * FROM trucks
WHERE org_id = @org_id AND deleted_at IS NULL
  AND status = 'ACTIVATED'
  AND code = ANY(@codes::text[])
ORDER BY code ASC;
