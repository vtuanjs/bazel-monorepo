-- +goose Up
CREATE TABLE public.apps (
    id          text NOT NULL,
    description text,
    deleted_at  timestamp with time zone,
    PRIMARY KEY (id)
);

-- +goose Down
DROP TABLE public.apps;
