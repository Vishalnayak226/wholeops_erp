-- ---------------------------------------------------------------------------
-- Item 648.9 - Guide words: what this business says, and what it means to
-- Guide ("maal aaya" means "receive goods"). One word can mean something else
-- for a role or a store, between two dates; the order is fixed (a store's
-- word, then a role's, then everyone's) in engines/guide_words.go.
--
-- Written by those who may change Locations; every signed-in person's Guide
-- reads the words that apply to them. Safe to run twice.
-- ---------------------------------------------------------------------------
INSERT INTO tenant_default.doctype_meta (name, module, module_key, document_type) VALUES
('GuideWord', 'Core', 'core', 'Master')
ON CONFLICT (name) DO NOTHING;

INSERT INTO tenant_default.doctype_fields
    (doctype_name, fieldname, label, fieldtype, mandatory, options, display_order) VALUES
('GuideWord', 'phrase', 'Words', 'Data', TRUE, NULL, 1),
('GuideWord', 'means', 'Means', 'Data', TRUE, NULL, 2),
('GuideWord', 'role', 'Role', 'Data', FALSE, NULL, 3),
('GuideWord', 'location', 'Store', 'Link', FALSE, 'Location', 4),
('GuideWord', 'from_date', 'From', 'Date', FALSE, NULL, 5),
('GuideWord', 'to_date', 'To', 'Date', FALSE, NULL, 6),
('GuideWord', 'status', 'Status', 'Select', TRUE, 'Active,Inactive', 7)
ON CONFLICT (doctype_name, fieldname) DO NOTHING;

DO $mig$
DECLARE
  schema_rec RECORD;
BEGIN
  FOR schema_rec IN
    SELECT schema_name FROM information_schema.schemata WHERE schema_name LIKE 'tenant\_%' ESCAPE '\'
  LOOP
    IF to_regclass(format('%I.doctype_meta', schema_rec.schema_name)) IS NULL THEN
      CONTINUE;
    END IF;

    IF schema_rec.schema_name <> 'tenant_default' THEN
      EXECUTE format($sql$
        INSERT INTO %I.doctype_meta (name, module, module_key, document_type)
        SELECT name, module, module_key, document_type
          FROM tenant_default.doctype_meta WHERE name = 'GuideWord'
        ON CONFLICT (name) DO NOTHING
      $sql$, schema_rec.schema_name);

      EXECUTE format($sql$
        INSERT INTO %I.doctype_fields
          (doctype_name, fieldname, label, fieldtype, mandatory, options, display_order)
        SELECT doctype_name, fieldname, label, fieldtype, mandatory, options, display_order
          FROM tenant_default.doctype_fields WHERE doctype_name = 'GuideWord'
        ON CONFLICT (doctype_name, fieldname) DO NOTHING
      $sql$, schema_rec.schema_name);
    END IF;

    EXECUTE format($sql$
      INSERT INTO %1$I.role_permissions
        (role, doctype_name, allow_read, allow_create, allow_update, allow_delete)
      SELECT role, 'GuideWord', allow_create OR allow_update, allow_create, allow_update, allow_delete
        FROM %1$I.role_permissions WHERE doctype_name = 'Location'
      ON CONFLICT (role, doctype_name) DO NOTHING
    $sql$, schema_rec.schema_name);
  END LOOP;
END
$mig$;
