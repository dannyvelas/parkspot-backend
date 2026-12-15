BEGIN;

ALTER TABLE visitor ALTER COLUMN access_end DROP NOT NULL;

-- pre-existing "forever" visitors were represented by setting access_end to
-- models.EndOfTime (9999-12-31 23:59:59 UTC); now that access_end can be
-- NULL, give them the real representation instead of the sentinel date
UPDATE visitor
SET access_end = NULL
WHERE access_end = extract(epoch from timestamp '9999-12-31 23:59:59+00')::bigint;

COMMIT;
