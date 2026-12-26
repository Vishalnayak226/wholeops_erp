-- ---------------------------------------------------------------------------
-- Item 646.11 (ask 646): a stock piece put to the business's own use. A
-- Material Issue says what the stock becomes (Store use or Fixed asset); the
-- Draft asset raised from it names the issue, and is Cancelled when the piece
-- comes back unused (engines/material_issue_asset.go).
--
-- Adds two optional fields and one status choice. Additive and idempotent,
-- replayed into every tenant schema. No issue or asset is changed.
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
      VALUES ('MaterialIssue', 'use_as', 'Use as', 'Select', FALSE, 'Store use,Fixed asset', 12),
             ('Asset', 'source_issue', 'Material Issue', 'Link', FALSE, 'MaterialIssue', 108)
      ON CONFLICT (doctype_name, fieldname) DO NOTHING
    $sql$, schema_rec.schema_name);
    EXECUTE format($sql$
      UPDATE %I.doctype_fields SET options = 'Draft,CWIP,Capitalised,Disposed,Cancelled'
       WHERE doctype_name = 'Asset' AND fieldname = 'status' AND options = 'Draft,CWIP,Capitalised,Disposed'
    $sql$, schema_rec.schema_name);
  END LOOP;
END
$mig$;
