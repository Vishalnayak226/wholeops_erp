-- ---------------------------------------------------------------------------
-- Item 646.12 (ask 646): asset tags. Every asset gets a printed tag from a
-- series of its own (FA-000123), so a tag on store equipment is never read as
-- an item for sale. A replaced tag stays on the asset under old_tags
-- (engines/asset_tags.go).
--
-- Adds the number series, two optional fields and a unique index on the tag.
-- Additive and idempotent, replayed into every tenant schema. No asset is
-- tagged here: a tag is given when it is first printed.
-- ---------------------------------------------------------------------------
DO $mig$
DECLARE
  schema_rec RECORD;
BEGIN
  FOR schema_rec IN
    SELECT schema_name FROM information_schema.schemata WHERE schema_name LIKE 'tenant\_%' ESCAPE '\'
  LOOP
    IF EXISTS (SELECT 1 FROM information_schema.tables
                WHERE table_schema = schema_rec.schema_name AND table_name = 'prefix_configs') THEN
      -- FAT when the client already numbers something else with FA.
      EXECUTE format($sql$
        INSERT INTO %1$I.prefix_configs (doc_type, prefix, separator, padding_width, reset_frequency, include_store)
        SELECT 'FA', CASE WHEN EXISTS (SELECT 1 FROM %1$I.prefix_configs WHERE UPPER(prefix) = 'FA') THEN 'FAT' ELSE 'FA' END, '-', 6, 'NEVER', FALSE
         WHERE NOT EXISTS (SELECT 1 FROM %1$I.prefix_configs WHERE doc_type = 'FA')
      $sql$, schema_rec.schema_name);
    END IF;

    IF EXISTS (SELECT 1 FROM information_schema.tables
                WHERE table_schema = schema_rec.schema_name AND table_name = 'doctype_fields') THEN
      EXECUTE format($sql$
        INSERT INTO %I.doctype_fields (doctype_name, fieldname, label, fieldtype, mandatory, display_order)
        VALUES ('Asset', 'tag_no', 'Tag', 'Data', FALSE, 109)
        ON CONFLICT (doctype_name, fieldname) DO NOTHING
      $sql$, schema_rec.schema_name);
    END IF;

    IF EXISTS (SELECT 1 FROM information_schema.tables
                WHERE table_schema = schema_rec.schema_name AND table_name = 'documents') THEN
      EXECUTE format($sql$
        CREATE UNIQUE INDEX IF NOT EXISTS idx_documents_asset_tag ON %I.documents ((data->>'tag_no'))
         WHERE doctype = 'Asset' AND COALESCE(data->>'tag_no', '') <> ''
      $sql$, schema_rec.schema_name);
    END IF;
  END LOOP;
END
$mig$;
