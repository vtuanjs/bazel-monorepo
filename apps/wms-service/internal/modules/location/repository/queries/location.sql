-- Global reference data — none of these queries take an org_id.

-- name: ListProvinces :many
SELECT * FROM provinces ORDER BY name ASC;

-- name: ListDistrictsByProvince :many
SELECT * FROM districts WHERE parent_code = @province_id ORDER BY name ASC;

-- name: ListWardsByDistrict :many
SELECT * FROM wards WHERE parent_code = @district_id ORDER BY COALESCE(name, name_with_type) ASC;
