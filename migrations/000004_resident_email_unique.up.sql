BEGIN;

ALTER TABLE resident ADD CONSTRAINT resident_email_key UNIQUE (email);

COMMIT;
