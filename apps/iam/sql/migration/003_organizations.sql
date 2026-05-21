-- +goose Up

-- ============================================================
-- 1. Organizations (supports hierarchy via parent_id)
-- ============================================================
CREATE TABLE IF NOT EXISTS organizations (
    id          TEXT         PRIMARY KEY DEFAULT uuid_generate_v7(),
    name        VARCHAR(255) NOT NULL,
    slug        VARCHAR(255) NOT NULL UNIQUE,
    parent_id   TEXT         REFERENCES organizations(id) ON DELETE RESTRICT,
    owner_id    TEXT         NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    status      VARCHAR(20)  NOT NULL DEFAULT 'active',
    metadata    JSONB        NOT NULL DEFAULT '{}',
    created_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_organizations_parent_id ON organizations(parent_id) WHERE parent_id IS NOT NULL;
CREATE INDEX idx_organizations_owner_id  ON organizations(owner_id);
CREATE INDEX idx_organizations_status    ON organizations(status);

-- ============================================================
-- 2. Organization memberships (user <-> org, with an org-level role)
-- ============================================================
CREATE TABLE IF NOT EXISTS organization_members (
    id              TEXT         PRIMARY KEY DEFAULT uuid_generate_v7(),
    organization_id TEXT         NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    user_id         TEXT         NOT NULL REFERENCES users(id)         ON DELETE CASCADE,
    role_id         TEXT         NOT NULL REFERENCES roles(id)         ON DELETE RESTRICT,
    status          VARCHAR(20)  NOT NULL DEFAULT 'active',
    joined_at       TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    created_at      TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ  NOT NULL DEFAULT NOW(),

    UNIQUE (organization_id, user_id)
);

CREATE INDEX idx_org_members_user_id ON organization_members(user_id);
CREATE INDEX idx_org_members_role_id ON organization_members(role_id);

-- ============================================================
-- 3. Organization invitations
-- ============================================================
CREATE TABLE IF NOT EXISTS organization_invitations (
    id              TEXT         PRIMARY KEY DEFAULT uuid_generate_v7(),
    organization_id TEXT         NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    email           VARCHAR(255) NOT NULL,
    role_id         TEXT         NOT NULL REFERENCES roles(id)         ON DELETE RESTRICT,
    invited_by      TEXT         NOT NULL REFERENCES users(id)         ON DELETE CASCADE,
    token           VARCHAR(255) NOT NULL UNIQUE,
    status          VARCHAR(20)  NOT NULL DEFAULT 'pending',
    expires_at      TIMESTAMPTZ  NOT NULL,
    created_at      TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ  NOT NULL DEFAULT NOW(),

    UNIQUE (organization_id, email)
);

CREATE INDEX idx_org_invitations_email  ON organization_invitations(email);
CREATE INDEX idx_org_invitations_token  ON organization_invitations(token);
CREATE INDEX idx_org_invitations_status ON organization_invitations(status) WHERE status = 'pending';

-- ============================================================
-- 4. Scope existing roles to organizations (nullable org_id)
-- ============================================================
ALTER TABLE roles ADD COLUMN organization_id TEXT REFERENCES organizations(id) ON DELETE CASCADE;

ALTER TABLE roles DROP CONSTRAINT roles_name_key;
CREATE UNIQUE INDEX uq_roles_name_global  ON roles(name)                    WHERE organization_id IS NULL;
CREATE UNIQUE INDEX uq_roles_name_per_org ON roles(organization_id, name)   WHERE organization_id IS NOT NULL;

-- +goose Down

DROP INDEX IF EXISTS uq_roles_name_per_org;
DROP INDEX IF EXISTS uq_roles_name_global;
ALTER TABLE roles ADD CONSTRAINT roles_name_key UNIQUE (name);
ALTER TABLE roles DROP COLUMN IF EXISTS organization_id;

DROP TABLE IF EXISTS organization_invitations;
DROP TABLE IF EXISTS organization_members;
DROP TABLE IF EXISTS organizations;
