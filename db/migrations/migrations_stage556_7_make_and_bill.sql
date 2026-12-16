-- ---------------------------------------------------------------------------
-- 556.7 (owner, 2026-12-16: "create manufacturing order, then completion and
-- then customer billing all in 1 click"): a production order may name the
-- customer it is made for and the rate, and links to the invoice it was billed
-- on.
--
-- Additive and optional: an order without a customer works as before. Safe to
-- run twice.
-- ---------------------------------------------------------------------------
DO $mig$
DECLARE
  schema_rec RECORD;
BEGIN
  FOR schema_rec IN
    SELECT schema_name FROM information_schema.schemata WHERE schema_name LIKE 'tenant\_%' ESCAPE '\'
  LOOP
    IF to_regclass(format('%I.doctype_fields', schema_rec.schema_name)) IS NULL THEN
      CONTINUE;
    END IF;

    EXECUTE format($sql$
      INSERT INTO %I.doctype_fields
        (doctype_name, fieldname, label, fieldtype, mandatory, options, display_order)
      SELECT f.* FROM (VALUES
        ('ProductionOrder', 'customer_id', 'Customer', 'Link', FALSE, 'Customer', 40),
        ('ProductionOrder', 'sale_rate', 'Rate before GST', 'Number', FALSE, NULL, 41),
        ('ProductionOrder', 'sales_invoice', 'Sales invoice', 'Link', FALSE, 'SalesInvoice', 42),
        ('SalesInvoice', 'production_order_id', 'Production order', 'Link', FALSE, 'ProductionOrder', 90)
      ) AS f(doctype_name, fieldname, label, fieldtype, mandatory, options, display_order)
       WHERE EXISTS (SELECT 1 FROM %I.doctype_meta m WHERE m.name = f.doctype_name)
      ON CONFLICT (doctype_name, fieldname) DO NOTHING
    $sql$, schema_rec.schema_name, schema_rec.schema_name);

    -- One order is billed once: the invoice is looked up by its order.
    EXECUTE format($sql$
      CREATE INDEX IF NOT EXISTS idx_documents_invoice_production_order
        ON %I.documents ((data->>'production_order_id'))
       WHERE doctype = 'SalesInvoice' AND data->>'production_order_id' IS NOT NULL
    $sql$, schema_rec.schema_name);
  END LOOP;
END
$mig$;
