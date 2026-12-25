-- Item 655.2: when an administrator last opened this person's sign-in locks.
--
-- The wait after wrong passwords lives in the server's memory, per name and
-- address. A sign-in inside that wait compares it with this time: a wait that
-- began before the unlock no longer counts. The host command (-unlock-user)
-- runs in another process, so memory alone could not carry it.
--
-- Additive: nullable, no default, no backfill.

ALTER TABLE tenant_default.users ADD COLUMN IF NOT EXISTS signin_unlocked_at TIMESTAMPTZ;

DO $$
DECLARE
  schema_rec RECORD;
BEGIN
  FOR schema_rec IN
    SELECT schema_name FROM information_schema.schemata
    WHERE schema_name LIKE 'tenant\_%' ESCAPE '\' AND schema_name <> 'tenant_default'
  LOOP
    EXECUTE format('ALTER TABLE IF EXISTS %I.users ADD COLUMN IF NOT EXISTS signin_unlocked_at TIMESTAMPTZ', schema_rec.schema_name);
  END LOOP;
END $$;
