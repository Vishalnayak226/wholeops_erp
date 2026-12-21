-- ---------------------------------------------------------------------------
-- Item 618.2 (ask 618): a purchase requisition says which kind of PO it
-- becomes - Goods (blank) or Company use (laptops, furniture, office items).
-- Its lines follow the same rule as the PO's, and Convert, Combine open
-- requests and an RFQ awarded from it make a PO of that type
-- (engines/procurement_company_use.go).
--
-- Adds the Type field to the requisition form, after Department. Additive and
-- idempotent, replayed into every tenant schema. No requisition is changed: one
-- with no type is a Goods request, as every request was before.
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
      VALUES ('PurchaseRequisition', 'po_kind', 'Type', 'Select', FALSE, 'Goods,Company use', 4)
      ON CONFLICT (doctype_name, fieldname) DO NOTHING
    $sql$, schema_rec.schema_name);
  END LOOP;
END
$mig$;
