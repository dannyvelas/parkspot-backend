BEGIN;

ALTER TABLE permit DROP CONSTRAINT permit_no_overlapping_car_dates;

DROP EXTENSION IF EXISTS btree_gist;

COMMIT;
