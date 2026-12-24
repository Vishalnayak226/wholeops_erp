-- ---------------------------------------------------------------------------
-- Item 604.3 (ask 604): the client's own Design No on a design.
--
-- A client that numbered its designs before the ERP keeps that number beside
-- the ERP's Design No. It is a field of its own, not design_number: one
-- client's own numbers look like the ERP's codes (D00001) and mean other
-- designs, so writing them to design_number would send MRP changes, offers
-- and uploads to the wrong design. Search finds a design by either.
-- Filled from Settings > Data Healer > Own Design No. Additive, safe to rerun.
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
      WHERE table_schema = schema_rec.schema_name AND table_name = 'doctype_fields');

    EXECUTE format($sql$
      INSERT INTO %I.doctype_fields (doctype_name, fieldname, label, fieldtype, mandatory, options, display_order)
      VALUES ('ProductFamily', 'own_design_no', 'Own Design No', 'Data', FALSE, NULL, 18)
      ON CONFLICT (doctype_name, fieldname) DO NOTHING
    $sql$, schema_rec.schema_name);
  END LOOP;
END
$mig$;
