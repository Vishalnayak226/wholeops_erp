-- Item 589.1 (ask 589, "yes, add the version to print history"): each print
-- records which PrintBridge release printed it, so a store PC's version can be
-- read from the ERP's print history instead of at the PC.
--
-- Additive and safe to run twice:
--   * print_job_log gains agent_version: every PrintBridge job and every
--     document print that went out through PrintBridge.
--   * sticker_print_log gains agent_version: the sticker print history.
-- Rows printed before this release keep no version; nothing is filled in.
DO $$
DECLARE
  schema_rec RECORD;
BEGIN
  FOR schema_rec IN
    SELECT schema_name FROM information_schema.schemata
    WHERE schema_name LIKE 'tenant\_%' ESCAPE '\'
  LOOP
    IF to_regclass(format('%I.print_job_log', schema_rec.schema_name)) IS NOT NULL THEN
      EXECUTE format('ALTER TABLE %I.print_job_log ADD COLUMN IF NOT EXISTS agent_version VARCHAR(20)', schema_rec.schema_name);
    END IF;
    IF to_regclass(format('%I.sticker_print_log', schema_rec.schema_name)) IS NOT NULL THEN
      EXECUTE format('ALTER TABLE %I.sticker_print_log ADD COLUMN IF NOT EXISTS agent_version VARCHAR(20)', schema_rec.schema_name);
    END IF;
  END LOOP;
END $$;
