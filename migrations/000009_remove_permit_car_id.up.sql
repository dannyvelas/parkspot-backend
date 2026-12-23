BEGIN;

ALTER TABLE permit DROP CONSTRAINT permit_no_overlapping_car_dates;

ALTER TABLE permit ADD CONSTRAINT permit_no_overlapping_resident_license_plate_dates
  EXCLUDE USING gist (resident_id WITH =, license_plate WITH =, int8range(start_ts, end_ts, '[]') WITH &&);

ALTER TABLE permit DROP COLUMN car_id;

COMMIT;
