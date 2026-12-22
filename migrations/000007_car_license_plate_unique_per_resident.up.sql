BEGIN;

ALTER TABLE car DROP CONSTRAINT car_license_plate_key;
ALTER TABLE car ADD CONSTRAINT car_resident_id_license_plate_key UNIQUE (resident_id, license_plate);

COMMIT;
