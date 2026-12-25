-- ---------------------------------------------------------------------------
-- Item 646.4 (ask 646, "Even our FA etc should easily manged"): a Company use
-- purchase is charged to the department that asked for it. The purchase order
-- and the asset gain a Department, picked from the Department list; the
-- receipt, return, bill and asset raised from the PO take it, and their
-- postings carry that department's cost centre
-- (engines/procurement_company_charge.go).
--
-- Adds the two optional fields. Additive and idempotent, replayed into every
-- tenant schema. No purchase order or asset is changed.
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
      VALUES ('PurchaseOrder', 'department', 'Department', 'Link', FALSE, 'Department', 107),
             ('Asset', 'department', 'Department', 'Link', FALSE, 'Department', 107)
      ON CONFLICT (doctype_name, fieldname) DO NOTHING
    $sql$, schema_rec.schema_name);
  END LOOP;
END
$mig$;
