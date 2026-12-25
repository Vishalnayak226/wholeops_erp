-- ---------------------------------------------------------------------------
-- Item 646.3 (ask 646, the owner's "seuqnce of po grn and to everything"): a
-- Company use purchase is numbered in its own series end to end - requisition
-- CPR, PO CPO (618.1), goods receipt CGRN and purchase return CPRT
-- (engines/procurement_company_use.go). A receipt, return or bill takes its
-- PO's type when it is saved.
--
-- Each new row is shaped like the client's own row for the trading series
-- (PR, GRN, PRT): separator, padding, reset, store segment and year format, so
-- the two read alike. A client with no such row gets the numbering defaults.
-- An existing CPR, CGRN or CPRT row is never touched.
--
-- Additive and idempotent, replayed into every tenant schema. No document is
-- changed: every receipt and return made before this keeps its number.
-- ---------------------------------------------------------------------------
DO $mig$
DECLARE
  schema_rec RECORD;
  pair TEXT[];
BEGIN
  FOR schema_rec IN
    SELECT schema_name FROM information_schema.schemata WHERE schema_name LIKE 'tenant\_%' ESCAPE '\'
  LOOP
    CONTINUE WHEN NOT EXISTS (
      SELECT 1 FROM information_schema.tables
       WHERE table_schema = schema_rec.schema_name AND table_name = 'prefix_configs');

    FOREACH pair SLICE 1 IN ARRAY ARRAY[['CPR', 'PR'], ['CGRN', 'GRN'], ['CPRT', 'PRT']]
    LOOP
      EXECUTE format($sql$
        INSERT INTO %I.prefix_configs (doc_type, prefix, separator, padding_width, reset_frequency, include_store, year_format, year_position)
        SELECT $1, $1, separator, padding_width, reset_frequency, include_store, year_format, year_position
          FROM %I.prefix_configs WHERE doc_type = $2
        ON CONFLICT (doc_type) DO NOTHING
      $sql$, schema_rec.schema_name, schema_rec.schema_name) USING pair[1], pair[2];
      EXECUTE format($sql$
        INSERT INTO %I.prefix_configs (doc_type, prefix, separator, padding_width, reset_frequency, include_store)
        VALUES ($1, $1, '/', 6, 'ANNUAL', TRUE)
        ON CONFLICT (doc_type) DO NOTHING
      $sql$, schema_rec.schema_name) USING pair[1];
    END LOOP;
  END LOOP;
END
$mig$;
