-- +goose Up

CREATE EXTENSION IF NOT EXISTS "pgcrypto";

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION uuid_generate_v7() RETURNS text
LANGUAGE plpgsql VOLATILE AS $$
DECLARE
  ts_hex   TEXT;
  rand_hex TEXT;
BEGIN
  ts_hex   := lpad(to_hex((extract(epoch FROM clock_timestamp()) * 1000)::bigint), 12, '0');
  rand_hex := encode(gen_random_bytes(9), 'hex');
  RETURN
    substr(ts_hex, 1, 8) || '-' ||
    substr(ts_hex, 9, 4) || '-' ||
    '7' || substr(rand_hex, 1, 3) || '-' ||
    (array['8','9','a','b'])[1 + (get_byte(gen_random_bytes(1), 0) % 4)] ||
    substr(rand_hex, 4, 3) || '-' ||
    substr(rand_hex, 7, 12);
END;
$$;
-- +goose StatementEnd

CREATE SEQUENCE IF NOT EXISTS org_code_seq START 1;

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION org_code_autoincrement_generate() RETURNS text
LANGUAGE plpgsql AS $$
BEGIN
  RETURN 'ORG' || LPAD(nextval('org_code_seq')::text, 6, '0');
END;
$$;
-- +goose StatementEnd

-- +goose Down

DROP FUNCTION IF EXISTS org_code_autoincrement_generate();
DROP SEQUENCE IF EXISTS org_code_seq;
DROP FUNCTION IF EXISTS uuid_generate_v7();
DROP EXTENSION IF EXISTS "pgcrypto";
