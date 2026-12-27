-- ---------------------------------------------------------------------------
-- Item 672.1 - Company items: what the business buys for itself (laptops,
-- tables, stationery), kept apart from the Item master it sells from. A
-- company item has its own number series (CI) and says how its value moves:
-- it loses value (depreciation), gains value (appreciation) or stays the same.
-- The rules are in engines/company_item.go; no Item or stock row changes.
--
-- Written and read by the roles that may write and read Items. Safe to run
-- twice.
-- ---------------------------------------------------------------------------
INSERT INTO tenant_default.doctype_meta (name, module, module_key, document_type) VALUES
('CompanyItem', 'Procurement', 'procurement', 'Master')
ON CONFLICT (name) DO NOTHING;

INSERT INTO tenant_default.doctype_fields
    (doctype_name, fieldname, label, fieldtype, mandatory, options, display_order) VALUES
('CompanyItem', 'code', 'Code', 'Data', TRUE, NULL, 1),
('CompanyItem', 'name', 'Name', 'Data', TRUE, NULL, 2),
('CompanyItem', 'kind', 'Kind', 'Select', TRUE, 'Asset,Used up', 3),
('CompanyItem', 'category', 'Category', 'Data', FALSE, NULL, 4),
('CompanyItem', 'uom', 'Unit', 'Data', FALSE, NULL, 5),
('CompanyItem', 'hsn_code', 'HSN Code', 'Data', TRUE, NULL, 6),
('CompanyItem', 'tax_treatment', 'Tax Treatment', 'Select', FALSE, 'Taxable,Exempt,Nil-Rated,Zero-Rated', 7),
('CompanyItem', 'gst_rate', 'GST Rate (%)', 'Number', TRUE, NULL, 8),
('CompanyItem', 'value_change', 'Value over time', 'Select', FALSE, 'Loses value,Gains value,Stays the same', 9),
('CompanyItem', 'useful_life_years', 'Life (years)', 'Number', FALSE, NULL, 10),
('CompanyItem', 'depreciation_rate', 'Depreciation (% a year)', 'Number', FALSE, NULL, 11),
('CompanyItem', 'appreciation_rate', 'Appreciation (% a year)', 'Number', FALSE, NULL, 12),
('CompanyItem', 'expense_account_code', 'Expense account', 'Data', FALSE, NULL, 13),
('CompanyItem', 'status', 'Status', 'Select', TRUE, 'Active,Inactive', 14)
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
          FROM tenant_default.doctype_meta WHERE name = 'CompanyItem'
        ON CONFLICT (name) DO NOTHING
      $sql$, schema_rec.schema_name);

      EXECUTE format($sql$
        INSERT INTO %I.doctype_fields
          (doctype_name, fieldname, label, fieldtype, mandatory, options, display_order)
        SELECT doctype_name, fieldname, label, fieldtype, mandatory, options, display_order
          FROM tenant_default.doctype_fields WHERE doctype_name = 'CompanyItem'
        ON CONFLICT (doctype_name, fieldname) DO NOTHING
      $sql$, schema_rec.schema_name);
    END IF;

    EXECUTE format($sql$
      INSERT INTO %1$I.role_permissions
        (role, doctype_name, allow_read, allow_create, allow_update, allow_delete)
      SELECT role, 'CompanyItem', allow_read, allow_create, allow_update, allow_delete
        FROM %1$I.role_permissions WHERE doctype_name = 'Item'
      ON CONFLICT (role, doctype_name) DO NOTHING
    $sql$, schema_rec.schema_name);
  END LOOP;
END
$mig$;
