-- ---------------------------------------------------------------------------
-- Item 646.13 (ask 646): asset counts. Staff scan the tags of one place, blind;
-- what does not match is counted again and then decided one by one
-- (engines/asset_count.go). Each scan is a record of its own, so many people
-- can count one place at the same time.
--
-- Adds the ACT number series, the two record types with their permissions and
-- an index on a count's scans. Additive and idempotent, replayed into every
-- tenant schema. No client record is touched.
-- ---------------------------------------------------------------------------
DO $mig$
DECLARE
  schema_rec RECORD;
BEGIN
  FOR schema_rec IN
    SELECT schema_name FROM information_schema.schemata
     WHERE schema_name = 'tenant_default' OR schema_name LIKE 'tenant\_%' ESCAPE '\'
  LOOP
    IF EXISTS (SELECT 1 FROM information_schema.tables
                WHERE table_schema = schema_rec.schema_name AND table_name = 'prefix_configs') THEN
      EXECUTE format($sql$
        INSERT INTO %1$I.prefix_configs (doc_type, prefix, separator, padding_width, reset_frequency, include_store)
        SELECT 'ACT', 'ACT', '/', 5, 'ANNUAL', TRUE
         WHERE NOT EXISTS (SELECT 1 FROM %1$I.prefix_configs WHERE doc_type = 'ACT')
      $sql$, schema_rec.schema_name);
    END IF;

    IF EXISTS (SELECT 1 FROM information_schema.tables
                WHERE table_schema = schema_rec.schema_name AND table_name = 'documents') THEN
      EXECUTE format($sql$
        CREATE INDEX IF NOT EXISTS idx_documents_asset_count_scan ON %I.documents ((data->>'count'))
         WHERE doctype = 'AssetCountScan'
      $sql$, schema_rec.schema_name);
    END IF;

    CONTINUE WHEN NOT EXISTS (
      SELECT 1 FROM information_schema.tables
       WHERE table_schema = schema_rec.schema_name AND table_name = 'doctype_fields');
    EXECUTE format($sql$
      INSERT INTO %I.doctype_meta (name, module, module_key, document_type) VALUES
        ('AssetCount', 'Finance', 'assets', 'Transaction'),
        ('AssetCountScan', 'Finance', 'assets', 'Transaction')
      ON CONFLICT (name) DO NOTHING
    $sql$, schema_rec.schema_name);
    EXECUTE format($sql$
      INSERT INTO %I.doctype_fields (doctype_name, fieldname, label, fieldtype, mandatory, options, display_order) VALUES
        ('AssetCount', 'code',       'Count no',   'Data',   FALSE, NULL, 1),
        ('AssetCount', 'location',   'Location',   'Link',   TRUE,  'Location', 2),
        ('AssetCount', 'started_by', 'Started by', 'Data',   FALSE, NULL, 3),
        ('AssetCount', 'reason',     'Reason',     'Data',   FALSE, NULL, 4),
        ('AssetCount', 'status',     'Status',     'Select', FALSE, 'Counting,Second count,Investigating,Closed,Cancelled', 5),
        ('AssetCountScan', 'count',    'Count',      'Link',   TRUE,  'AssetCount', 1),
        ('AssetCountScan', 'location', 'Location',   'Link',   TRUE,  'Location', 2),
        ('AssetCountScan', 'asset',    'Asset',      'Link',   FALSE, 'Asset', 3),
        ('AssetCountScan', 'code',     'Code',       'Data',   FALSE, NULL, 4),
        ('AssetCountScan', 'round',    'Round',      'Number', FALSE, NULL, 5),
        ('AssetCountScan', 'by',       'Counted by', 'Data',   FALSE, NULL, 6),
        ('AssetCountScan', 'status',   'Status',     'Select', FALSE, 'Recorded', 7)
      ON CONFLICT (doctype_name, fieldname) DO NOTHING
    $sql$, schema_rec.schema_name);

    CONTINUE WHEN NOT EXISTS (
      SELECT 1 FROM information_schema.tables
       WHERE table_schema = schema_rec.schema_name AND table_name = 'role_permissions');
    -- A Store Manager runs counts but does not read the raw scans: a count
    -- stays blind while it is counted.
    EXECUTE format($sql$
      INSERT INTO %I.role_permissions (role, doctype_name, allow_read, allow_create, allow_update, allow_delete) VALUES
        ('Super Admin',   'AssetCount', TRUE, TRUE, FALSE, FALSE),
        ('HR/Admin',      'AssetCount', TRUE, TRUE, FALSE, FALSE),
        ('Store Manager', 'AssetCount', TRUE, TRUE, FALSE, FALSE),
        ('Super Admin',   'AssetCountScan', TRUE, FALSE, FALSE, FALSE),
        ('HR/Admin',      'AssetCountScan', TRUE, FALSE, FALSE, FALSE)
      ON CONFLICT (role, doctype_name) DO NOTHING
    $sql$, schema_rec.schema_name);
  END LOOP;
END $mig$;
