-- +goose Up
ALTER TABLE public.roles RENAME COLUMN "group" TO app_id;
ALTER TABLE public.roles ALTER COLUMN app_id DROP NOT NULL;
ALTER TABLE public.roles ADD CONSTRAINT roles_app_id_fkey FOREIGN KEY (app_id) REFERENCES public.apps(id);

-- +goose Down
ALTER TABLE public.roles DROP CONSTRAINT IF EXISTS roles_app_id_fkey;
ALTER TABLE public.roles ALTER COLUMN app_id SET NOT NULL;
ALTER TABLE public.roles RENAME COLUMN app_id TO "group";
