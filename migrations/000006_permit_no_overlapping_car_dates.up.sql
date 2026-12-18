BEGIN;

CREATE EXTENSION IF NOT EXISTS btree_gist;

ALTER TABLE permit ADD CONSTRAINT permit_no_overlapping_car_dates
  EXCLUDE USING gist (car_id WITH =, int8range(start_ts, end_ts, '[]') WITH &&);

COMMIT;
