-- +goose Up

ALTER TABLE audit_logs ENABLE ROW LEVEL SECURITY;

-- Permissive policy: filters by org_id when the session variable is set,
-- otherwise allows all rows (no restriction).
-- To activate filtering, set before querying:
--   SET LOCAL app.current_org_id = '<org_id>';
CREATE POLICY org_isolation ON audit_logs
    AS PERMISSIVE
    FOR ALL
    USING (
        current_setting('app.current_org_id', true) IS NULL
        OR current_setting('app.current_org_id', true) = ''
        OR org_id = current_setting('app.current_org_id', true)
    );

-- +goose Down

DROP POLICY IF EXISTS org_isolation ON audit_logs;
ALTER TABLE audit_logs DISABLE ROW LEVEL SECURITY;
