BEGIN;

ALTER TABLE permit ADD COLUMN car_id UUID;

ALTER TABLE permit DROP CONSTRAINT permit_no_overlapping_resident_license_plate_dates;

ALTER TABLE permit ADD CONSTRAINT permit_no_overlapping_car_dates
  EXCLUDE USING gist (car_id WITH =, int8range(start_ts, end_ts, '[]') WITH &&);

COMMIT;
