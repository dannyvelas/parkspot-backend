BEGIN;

-- NOT NULL can't come back while any row is NULL; restore the sentinel this
-- migration's up.sql backfilled away from, which is lossy for any visitor
-- that was made "forever" via NULL (vs. the old sentinel) in between
UPDATE visitor
SET access_end = extract(epoch from timestamp '9999-12-31 23:59:59+00')::bigint
WHERE access_end IS NULL;

ALTER TABLE visitor ALTER COLUMN access_end SET NOT NULL;

COMMIT;
