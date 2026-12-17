-- ---------------------------------------------------------------------------
-- Item 572.1 - the sticker print history says when a print did not go out.
--
-- A history row is written when the labels are asked for, before they reach
-- the printer, so a print PrintBridge refused looked like any other. outcome
-- is 'Failed' while a print has not gone out, with the printer's reason in
-- error_detail; blank for every other row, old ones included.
--
-- Additive and idempotent, replayed into every tenant schema.
-- ---------------------------------------------------------------------------
DO $mig$
DECLARE
  schema_rec RECORD;
BEGIN
  FOR schema_rec IN
    SELECT schema_name FROM information_schema.schemata WHERE schema_name LIKE 'tenant\_%' ESCAPE '\'
  LOOP
    CONTINUE WHEN NOT EXISTS (
      SELECT 1 FROM information_schema.tables
      WHERE table_schema = schema_rec.schema_name AND table_name = 'sticker_print_log');

    EXECUTE format('ALTER TABLE %I.sticker_print_log ADD COLUMN IF NOT EXISTS outcome VARCHAR(20)', schema_rec.schema_name);
    EXECUTE format('ALTER TABLE %I.sticker_print_log ADD COLUMN IF NOT EXISTS error_detail VARCHAR(500)', schema_rec.schema_name);
  END LOOP;
END
$mig$;
