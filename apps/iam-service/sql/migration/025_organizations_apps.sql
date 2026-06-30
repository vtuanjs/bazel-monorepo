-- +goose Up
ALTER TABLE public.organizations
    ADD COLUMN apps text[] NOT NULL DEFAULT '{}';

-- +goose Down
ALTER TABLE public.organizations
    DROP COLUMN apps;
