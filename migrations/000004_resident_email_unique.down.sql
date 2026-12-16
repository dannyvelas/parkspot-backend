BEGIN;

ALTER TABLE resident DROP CONSTRAINT resident_email_key;

COMMIT;
