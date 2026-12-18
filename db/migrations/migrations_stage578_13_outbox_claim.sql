-- 578.13: an outbox event is claimed before anything leaves the server, so two
-- servers never send the same one and a send cut off part-way is seen. Additive:
-- existing rows read NULL, and the previous version ignores the column and the
-- two new status values (Sending, Unconfirmed), which it never picks up.
--   claimed_at - when a worker took the event; NULL = never claimed
ALTER TABLE tenant_default.integration_event_outbox ADD COLUMN IF NOT EXISTS claimed_at TIMESTAMPTZ;

DO $$
DECLARE
  schema_rec RECORD;
BEGIN
  FOR schema_rec IN
    SELECT schema_name FROM information_schema.schemata
    WHERE schema_name LIKE 'tenant\_%' ESCAPE '\' AND schema_name <> 'tenant_default'
  LOOP
    EXECUTE format('ALTER TABLE IF EXISTS %I.integration_event_outbox ADD COLUMN IF NOT EXISTS claimed_at TIMESTAMPTZ', schema_rec.schema_name);
  END LOOP;
END $$;
