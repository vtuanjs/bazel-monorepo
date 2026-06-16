-- +goose Up

ALTER TABLE feature_flags ADD COLUMN inverse BOOLEAN NOT NULL DEFAULT TRUE;

ALTER TABLE feature_flags DROP COLUMN org_percentage;

-- +goose Down

ALTER TABLE feature_flags ADD COLUMN org_percentage SMALLINT NOT NULL DEFAULT 0
    CHECK (org_percentage BETWEEN 0 AND 100);

ALTER TABLE feature_flags DROP COLUMN inverse;
