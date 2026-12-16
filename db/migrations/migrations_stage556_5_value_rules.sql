-- ---------------------------------------------------------------------------
-- 556.5 (owner, 2026-12-16: "10 ERP property to 50-100 PIM property by rules
-- which are written by user"): PIM value rules.
--
-- PIMValueRule (a master) is one formula that fills one property of the items
-- it is for. The formula is read by internal/formula: it can read an item's
-- fields and return a value, nothing else.
--
-- pim_rule_values remembers what a rule wrote, so a value a person typed is
-- told apart from a rule's own and is never overwritten by a rule that only
-- fills, and what was there before, so a run can be undone.
--   target  property:<code>, item:<field> or content:<field>
--
-- change_cursors is how far each reader of changed records has got (value
-- rules here, workflows in 556.6).
--
-- New and empty: nothing changes on deploy. Safe to run twice.
-- ---------------------------------------------------------------------------
INSERT INTO tenant_default.doctype_meta (name, module, module_key, document_type) VALUES
('PIMValueRule', 'PIM', 'pim', 'Master')
ON CONFLICT (name) DO NOTHING;

INSERT INTO tenant_default.doctype_fields
    (doctype_name, fieldname, label, fieldtype, mandatory, options, display_order) VALUES
('PIMValueRule', 'code', 'Rule', 'Data', TRUE, NULL, 1),
('PIMValueRule', 'name', 'Name', 'Data', TRUE, NULL, 2),
('PIMValueRule', 'target', 'Fills', 'Data', TRUE, NULL, 3),
('PIMValueRule', 'formula', 'Formula', 'Text', TRUE, NULL, 4),
('PIMValueRule', 'condition', 'Only for', 'Text', FALSE, NULL, 5),
('PIMValueRule', 'write_mode', 'Writes', 'Select', TRUE, 'Fill empty,Replace', 6),
('PIMValueRule', 'run_mode', 'Runs', 'Select', TRUE, 'On every change,Only when run', 7),
('PIMValueRule', 'sequence', 'Order', 'Number', FALSE, NULL, 8),
('PIMValueRule', 'status', 'Status', 'Select', TRUE, 'Active,Inactive,Pending Approval', 9),
('PIMValueRule', 'approved_by', 'Approved by', 'Data', FALSE, NULL, 10),
('PIMValueRule', 'last_run_at', 'Last run', 'Data', FALSE, NULL, 11),
('PIMValueRule', 'last_result', 'Last result', 'Data', FALSE, NULL, 12)
ON CONFLICT (doctype_name, fieldname) DO NOTHING;

-- The same split as PIMTransformRule: Store Manager writes rules, only Super
-- Admin deletes one.
INSERT INTO tenant_default.role_permissions
    (role, doctype_name, allow_read, allow_create, allow_update, allow_delete) VALUES
('Super Admin',   'PIMValueRule', TRUE, TRUE, TRUE, TRUE),
('Store Manager', 'PIMValueRule', TRUE, TRUE, TRUE, FALSE)
ON CONFLICT (role, doctype_name) DO NOTHING;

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

    EXECUTE format($sql$
      CREATE TABLE IF NOT EXISTS %I.pim_rule_values (
        item_code   TEXT         NOT NULL,
        target      TEXT         NOT NULL,
        rule        TEXT         NOT NULL,
        value       TEXT         NOT NULL DEFAULT '',
        before      TEXT         NOT NULL DEFAULT '',
        written_at  TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP,
        PRIMARY KEY (item_code, target)
      )
    $sql$, schema_rec.schema_name);

    EXECUTE format($sql$
      CREATE INDEX IF NOT EXISTS idx_pim_rule_values_rule ON %I.pim_rule_values (rule, item_code)
    $sql$, schema_rec.schema_name);

    EXECUTE format($sql$
      CREATE TABLE IF NOT EXISTS %I.change_cursors (
        name  TEXT       PRIMARY KEY,
        at    TIMESTAMP  NOT NULL
      )
    $sql$, schema_rec.schema_name);

    EXECUTE format($sql$
      CREATE UNIQUE INDEX IF NOT EXISTS idx_documents_pim_value_rule_code_unique
        ON %I.documents (UPPER(data->>'code'))
       WHERE doctype = 'PIMValueRule' AND deleted_at IS NULL
    $sql$, schema_rec.schema_name);

    IF schema_rec.schema_name <> 'tenant_default' THEN
      EXECUTE format($sql$
        INSERT INTO %I.doctype_meta (name, module, module_key, document_type)
        SELECT name, module, module_key, document_type
          FROM tenant_default.doctype_meta WHERE name = 'PIMValueRule'
        ON CONFLICT (name) DO NOTHING
      $sql$, schema_rec.schema_name);

      EXECUTE format($sql$
        INSERT INTO %I.doctype_fields
          (doctype_name, fieldname, label, fieldtype, mandatory, options, display_order)
        SELECT doctype_name, fieldname, label, fieldtype, mandatory, options, display_order
          FROM tenant_default.doctype_fields WHERE doctype_name = 'PIMValueRule'
        ON CONFLICT (doctype_name, fieldname) DO NOTHING
      $sql$, schema_rec.schema_name);

      EXECUTE format($sql$
        INSERT INTO %I.role_permissions
          (role, doctype_name, allow_read, allow_create, allow_update, allow_delete)
        SELECT role, doctype_name, allow_read, allow_create, allow_update, allow_delete
          FROM tenant_default.role_permissions WHERE doctype_name = 'PIMValueRule'
        ON CONFLICT (role, doctype_name) DO NOTHING
      $sql$, schema_rec.schema_name);
    END IF;
  END LOOP;
END
$mig$;
