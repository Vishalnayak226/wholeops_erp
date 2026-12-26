-- ---------------------------------------------------------------------------
-- Item 646.10 (ask 646): one vendor bill may cover several purchase orders and
-- goods receipts. The bill is kept as one VendorInvoice per receipt, all with
-- the same number and one bill_group (engines/vendor_bill_group.go).
--
-- 1. Three optional fields: "Bill covers other receipts" on the goods receipt,
--    and the group and the person a held bill waits on, on the vendor bill.
-- 2. The unique index on vendor + bill number + financial year lets the parts
--    of one group in, one per receipt. A bill outside a group is held to one
--    per number exactly as before. The new index is made before the old one is
--    taken away, and every record the old one allowed the new one allows.
--
-- Safe to run twice, replayed into every tenant schema. No record is changed.
-- ---------------------------------------------------------------------------
DO $mig$
DECLARE
  schema_rec RECORD;
  old_index TEXT;
BEGIN
  FOR schema_rec IN
    SELECT schema_name FROM information_schema.schemata WHERE schema_name LIKE 'tenant\_%' ESCAPE '\'
  LOOP
    IF EXISTS (SELECT 1 FROM information_schema.tables
                WHERE table_schema = schema_rec.schema_name AND table_name = 'doctype_fields') THEN
      EXECUTE format($sql$
        INSERT INTO %I.doctype_fields (doctype_name, fieldname, label, fieldtype, mandatory, options, display_order)
        VALUES ('GRN', 'bill_shared', 'Bill covers other receipts', 'Select', FALSE, ',Yes', 125),
               ('VendorInvoice', 'bill_group', 'Bill group', 'Data', FALSE, NULL, 101),
               ('VendorInvoice', 'hold_owner', 'Waiting on', 'Data', FALSE, NULL, 102)
        ON CONFLICT (doctype_name, fieldname) DO NOTHING
      $sql$, schema_rec.schema_name);
    END IF;

    CONTINUE WHEN NOT EXISTS (SELECT 1 FROM information_schema.tables
                               WHERE table_schema = schema_rec.schema_name AND table_name = 'documents');
    SELECT indexname INTO old_index FROM pg_indexes
     WHERE schemaname = schema_rec.schema_name AND tablename = 'documents'
       AND indexdef LIKE 'CREATE UNIQUE INDEX%' AND indexdef LIKE '%vendor_id%' AND indexdef LIKE '%invoice_number%'
       AND indexdef LIKE '%financial_year%' AND indexdef NOT LIKE '%bill_group%'
     LIMIT 1;
    CONTINUE WHEN old_index IS NULL;

    EXECUTE format($sql$
      CREATE UNIQUE INDEX IF NOT EXISTS idx_vendor_invoice_dedup_receipt ON %I.documents
        ((data->>'vendor_id'), (data->>'invoice_number'), (data->>'financial_year'),
         (CASE WHEN COALESCE(data->>'bill_group', '') <> '' THEN COALESCE(data->>'grn_id', '') ELSE '' END))
        WHERE doctype = 'VendorInvoice'
    $sql$, schema_rec.schema_name);
    EXECUTE format('DROP INDEX IF EXISTS %I.%I', schema_rec.schema_name, old_index);
    -- The old name stays, so replaying the migration that first made it is still a no-op.
    EXECUTE format('ALTER INDEX %I.idx_vendor_invoice_dedup_receipt RENAME TO idx_vendor_invoice_dedup', schema_rec.schema_name);
  END LOOP;
END
$mig$;
