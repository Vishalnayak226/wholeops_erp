-- ---------------------------------------------------------------------------
-- 573.1 to 573.3 (owner, 2026-12-17): a column of an export or import
-- template, and a channel's field mapping, may be a formula instead of a plain
-- field. Each gets a place for it, and the plain field is no longer required
-- beside it (the engine asks for one of the two).
--
-- Additive: every template and mapping stays as it was. Safe to run twice.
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
      UPDATE %I.doctype_fields f
         SET options = (
           SELECT (jsonb_agg(CASE WHEN c.value->>'key' IN ('field_key', 'source_column') THEN c.value - 'required' ELSE c.value END ORDER BY c.ordinality)
                   || '[{"key":"formula","label":"Formula","type":"text"}]'::jsonb)::text
             FROM jsonb_array_elements(f.options::jsonb) WITH ORDINALITY c)
       WHERE f.doctype_name IN ('PIMExportTemplate', 'PIMImportTemplate')
         AND f.fieldname = 'column_mappings'
         AND f.options LIKE '[%%'
         AND f.options NOT LIKE '%%"formula"%%'
    $sql$, schema_rec.schema_name);

    EXECUTE format($sql$
      INSERT INTO %I.doctype_fields
        (doctype_name, fieldname, label, fieldtype, mandatory, options, display_order)
      SELECT 'ChannelFieldMap', 'formula', 'Formula', 'Data', FALSE, NULL, 7
       WHERE EXISTS (SELECT 1 FROM %I.doctype_meta m WHERE m.name = 'ChannelFieldMap')
      ON CONFLICT (doctype_name, fieldname) DO NOTHING
    $sql$, schema_rec.schema_name, schema_rec.schema_name);

    EXECUTE format($sql$
      UPDATE %I.doctype_fields SET mandatory = FALSE
       WHERE doctype_name = 'ChannelFieldMap' AND fieldname = 'source_field' AND mandatory
    $sql$, schema_rec.schema_name);
  END LOOP;
END
$mig$;
