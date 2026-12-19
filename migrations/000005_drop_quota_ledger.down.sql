BEGIN;

CREATE TABLE quota_ledger(
  id SERIAL PRIMARY KEY UNIQUE NOT NULL,
  resident_id CHAR(8) REFERENCES resident(id) ON DELETE CASCADE NOT NULL,
  quota_year_utc INT NOT NULL,
  amount SMALLINT NOT NULL,
  entry_type TEXT NOT NULL CHECK (entry_type IN ('PERMIT', 'ADMIN_ADJUSTMENT')),
  permit_id INT REFERENCES permit(id),
  created_by_admin_id TEXT REFERENCES admin(id),
  note TEXT,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX quota_ledger_resident_year_utc_idx ON quota_ledger (resident_id, quota_year_utc);

COMMIT;
