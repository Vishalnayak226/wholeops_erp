-- 646.15 (ask 658): the GST side of a fixed asset. Each asset says whether its
-- GST is claimed as input credit or stays in its cost, how much it was and
-- from what date the credit runs (CGST section 18(6) counts quarters from it),
-- and whether income-tax depreciation is claimed on that GST (section 16(3)
-- allows one or the other). Additive; safe to run twice.
DO $mig$
DECLARE schema_rec RECORD;
BEGIN
  FOR schema_rec IN
    SELECT schema_name FROM information_schema.schemata WHERE schema_name LIKE 'tenant\_%' ESCAPE '\'
  LOOP
    IF EXISTS (SELECT 1 FROM information_schema.tables
               WHERE table_schema = schema_rec.schema_name AND table_name = 'doctype_fields') THEN
      EXECUTE format($sql$
        INSERT INTO %I.doctype_fields (doctype_name, fieldname, label, fieldtype, mandatory, options, display_order)
        VALUES ('Asset', 'gst_amount', 'GST', 'Number', FALSE, NULL, 110),
               ('Asset', 'gst_rate', 'GST %%', 'Number', FALSE, NULL, 111),
               ('Asset', 'itc', 'GST credit', 'Select', FALSE, 'Eligible,Blocked', 112),
               ('Asset', 'itc_date', 'GST credit from', 'Date', FALSE, NULL, 113),
               ('Asset', 'tax_depreciation_on_gst', 'Tax depreciation on GST', 'Select', FALSE, 'No,Yes', 114)
        ON CONFLICT (doctype_name, fieldname) DO NOTHING
      $sql$, schema_rec.schema_name);
    END IF;
  END LOOP;
END $mig$;
