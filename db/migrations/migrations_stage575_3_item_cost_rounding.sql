-- ---------------------------------------------------------------------------
-- Item 575.3 - the paise lost when an average cost is rounded.
--
-- avg_unit_cost_paise is a whole paisa, so a receipt that moves the average
-- leaves up to half a paisa a unit in ledger 1200 that units x rate does not
-- show. rounding_paise adds those up per item: what the ledger holds beyond
-- units x rate. The stock value checks count it, so they stay tied.
--
-- Additive and idempotent, replayed into every tenant schema. Starts at 0 for
-- every item: no past figure is changed.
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
      WHERE table_schema = schema_rec.schema_name AND table_name = 'item_cost');

    EXECUTE format('ALTER TABLE %I.item_cost ADD COLUMN IF NOT EXISTS rounding_paise NUMERIC(20,4) NOT NULL DEFAULT 0', schema_rec.schema_name);
  END LOOP;
END
$mig$;
