-- 577.1: the Progress list shows each long action under its own module, so a
-- job row says which one it belongs to. Additive: existing rows read '' and
-- take their job type's module, as engines/jobs_my_tasks.go decides.
--   module - the sidebar module ("pim", "procurement", ...); '' = the type's own
ALTER TABLE tenant_default.async_jobs ADD COLUMN IF NOT EXISTS module TEXT NOT NULL DEFAULT '';

DO $$
DECLARE
  schema_rec RECORD;
BEGIN
  FOR schema_rec IN
    SELECT schema_name FROM information_schema.schemata
    WHERE schema_name LIKE 'tenant\_%' ESCAPE '\' AND schema_name <> 'tenant_default'
  LOOP
    EXECUTE format('ALTER TABLE IF EXISTS %I.async_jobs ADD COLUMN IF NOT EXISTS module TEXT NOT NULL DEFAULT ''''', schema_rec.schema_name);
  END LOOP;
END $$;
