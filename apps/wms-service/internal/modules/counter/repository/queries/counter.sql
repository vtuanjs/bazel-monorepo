-- name: NextCounter :one
INSERT INTO counters (org_id, name, last_date, current_val)
VALUES (@org_id, @name, CURRENT_DATE, 1)
ON CONFLICT (org_id, name) DO UPDATE
  SET current_val = CASE
        WHEN counters.last_date = CURRENT_DATE THEN counters.current_val + 1
        ELSE 1
      END,
      last_date   = CURRENT_DATE,
      updated_at  = NOW()
RETURNING current_val, last_date;
