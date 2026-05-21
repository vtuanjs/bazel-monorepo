-- Auto-create per-app databases on first postgres container start.
-- Uses \gexec so missing databases are created idempotently.
SELECT 'CREATE DATABASE iam'         WHERE NOT EXISTS (SELECT FROM pg_database WHERE datname = 'iam')\gexec
SELECT 'CREATE DATABASE identity'    WHERE NOT EXISTS (SELECT FROM pg_database WHERE datname = 'identity')\gexec
SELECT 'CREATE DATABASE payments'    WHERE NOT EXISTS (SELECT FROM pg_database WHERE datname = 'payments')\gexec
SELECT 'CREATE DATABASE api_gateway' WHERE NOT EXISTS (SELECT FROM pg_database WHERE datname = 'api_gateway')\gexec
