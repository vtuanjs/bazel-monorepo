-- +goose Up

CREATE TABLE IF NOT EXISTS org_member_roles (
    id              TEXT        PRIMARY KEY DEFAULT uuid_generate_v7(),
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ,
    deleted_at      TIMESTAMPTZ,
    version         INT         NOT NULL DEFAULT 0,
    created_by_id   TEXT        REFERENCES users(id),
    updated_by_id   TEXT        REFERENCES users(id),

    org_member_id   TEXT        NOT NULL REFERENCES org_members(id),
    role_id         TEXT        NOT NULL REFERENCES roles(id)
);

-- One active assignment of a role per member; soft-deleted rows are ignored so a
-- role can be re-assigned after removal.
CREATE UNIQUE INDEX IF NOT EXISTS org_member_roles_member_role_active_key
    ON org_member_roles (org_member_id, role_id)
    WHERE deleted_at IS NULL;

-- Backfill the existing single role into the junction table.
INSERT INTO org_member_roles (org_member_id, role_id, created_by_id, updated_by_id)
SELECT id, role_id, created_by_id, updated_by_id
FROM org_members;

ALTER TABLE org_members DROP COLUMN role_id;

-- +goose Down

ALTER TABLE org_members ADD COLUMN role_id TEXT REFERENCES roles(id);

UPDATE org_members m
SET role_id = (
    SELECT omr.role_id
    FROM org_member_roles omr
    WHERE omr.org_member_id = m.id
      AND omr.deleted_at IS NULL
    ORDER BY omr.created_at
    LIMIT 1
);

ALTER TABLE org_members ALTER COLUMN role_id SET NOT NULL;

DROP TABLE IF EXISTS org_member_roles;
