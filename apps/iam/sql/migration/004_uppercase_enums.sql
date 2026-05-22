-- +goose Up

-- users.status
UPDATE users SET status = UPPER(status) WHERE status != UPPER(status);
ALTER TABLE users ALTER COLUMN status SET DEFAULT 'ACTIVE';

-- tokens.kind
UPDATE tokens SET kind = UPPER(kind) WHERE kind != UPPER(kind);

-- organizations.status
UPDATE organizations SET status = UPPER(status) WHERE status != UPPER(status);
ALTER TABLE organizations ALTER COLUMN status SET DEFAULT 'ACTIVE';

-- organization_members.status
UPDATE organization_members SET status = UPPER(status) WHERE status != UPPER(status);
ALTER TABLE organization_members ALTER COLUMN status SET DEFAULT 'ACTIVE';

-- organization_invitations.status
DROP INDEX IF EXISTS idx_org_invitations_status;
UPDATE organization_invitations SET status = UPPER(status) WHERE status != UPPER(status);
ALTER TABLE organization_invitations ALTER COLUMN status SET DEFAULT 'PENDING';
CREATE INDEX idx_org_invitations_status ON organization_invitations(status) WHERE status = 'PENDING';

-- +goose Down

-- organization_invitations.status
DROP INDEX IF EXISTS idx_org_invitations_status;
UPDATE organization_invitations SET status = LOWER(status) WHERE status != LOWER(status);
ALTER TABLE organization_invitations ALTER COLUMN status SET DEFAULT 'pending';
CREATE INDEX idx_org_invitations_status ON organization_invitations(status) WHERE status = 'pending';

-- organization_members.status
UPDATE organization_members SET status = LOWER(status) WHERE status != LOWER(status);
ALTER TABLE organization_members ALTER COLUMN status SET DEFAULT 'active';

-- organizations.status
UPDATE organizations SET status = LOWER(status) WHERE status != LOWER(status);
ALTER TABLE organizations ALTER COLUMN status SET DEFAULT 'active';

-- tokens.kind
UPDATE tokens SET kind = LOWER(kind) WHERE kind != LOWER(kind);

-- users.status
UPDATE users SET status = LOWER(status) WHERE status != LOWER(status);
ALTER TABLE users ALTER COLUMN status SET DEFAULT 'active';
