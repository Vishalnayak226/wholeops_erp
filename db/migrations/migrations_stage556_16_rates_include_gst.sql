-- ---------------------------------------------------------------------------
-- 556.16 (owner, 2026-12-17: "Yes to above"): a price list says whether its
-- rates include GST, so every screen that reads a rate reads it the same way.
--
-- Additive and optional: a blank answer leaves every price as it was. Safe to
-- run twice.
-- ---------------------------------------------------------------------------
DO $mig$
DECLARE
  schema_rec RECORD;
BEGIN
  FOR schema_rec IN
    SELECT schema_name FROM information_schema.schemata WHERE schema_name LIKE 'tenant\_%' ESCAPE '\'
  LOOP
    IF to_regclass(format('%I.doctype_fields', schema_rec.schema_name)) IS NULL THEN
      CONTINUE;
    END IF;

    EXECUTE format($sql$
      INSERT INTO %I.doctype_fields
        (doctype_name, fieldname, label, fieldtype, mandatory, options, display_order)
      SELECT 'PriceListVersion', 'rates_include_gst', 'Rates include GST', 'Select', FALSE, ',Yes,No', 9
       WHERE EXISTS (SELECT 1 FROM %I.doctype_meta m WHERE m.name = 'PriceListVersion')
      ON CONFLICT (doctype_name, fieldname) DO NOTHING
    $sql$, schema_rec.schema_name, schema_rec.schema_name);
  END LOOP;
END
$mig$;
