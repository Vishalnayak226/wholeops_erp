-- ---------------------------------------------------------------------------
-- Item 646.1 (ask 646, the owner's "Diif dept will raise"): a Department gains
-- its Head (a user, picked from the user list) and its Cost centre. The head
-- sees the department's requisitions and approves its Company use requests
-- (646.2, engines/procurement_department.go); the cost centre is where the
-- department's company buying is charged (646.4).
--
-- Adds the two fields to the Department form, after Status. Additive and
-- idempotent, replayed into every tenant schema. No department is changed:
-- one with no head keeps the approval rules it had.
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
      VALUES ('Department', 'head_user', 'Head', 'Data', FALSE, NULL, 4),
             ('Department', 'cost_center', 'Cost centre', 'Link', FALSE, 'CostCenter', 5)
      ON CONFLICT (doctype_name, fieldname) DO NOTHING
    $sql$, schema_rec.schema_name);
  END LOOP;
END
$mig$;
