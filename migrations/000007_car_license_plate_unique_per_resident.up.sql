BEGIN;

DO $$
DECLARE
  old_constraint_name text;
BEGIN
  SELECT conname INTO old_constraint_name
  FROM pg_constraint
  WHERE conrelid = 'car'::regclass
    AND contype = 'u'
    AND pg_get_constraintdef(oid) = 'UNIQUE (license_plate)';

  IF old_constraint_name IS NULL THEN
    RAISE EXCEPTION 'could not find a UNIQUE (license_plate) constraint on car';
  END IF;

  EXECUTE format('ALTER TABLE car DROP CONSTRAINT %I', old_constraint_name);
END $$;

ALTER TABLE car ADD CONSTRAINT car_resident_id_license_plate_key UNIQUE (resident_id, license_plate);

COMMIT;
