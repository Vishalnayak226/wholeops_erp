-- ---------------------------------------------------------------------------
-- Item 618.1 (ask 618, the owner's "One PO ... for core company, One for
-- asset/non asset like laptop table etc"): a purchase order's type gains
-- Company use - laptops, furniture and office items the business keeps or uses
-- itself (engines/procurement_company_use.go).
--
--   1. PurchaseOrder.po_kind (Goods, Service) gains "Company use", appended
--      only where it is missing.
--   2. A Company use PO draws its number from its own series, CPO. Its row is
--      shaped like the client's own PO series (separator, padding, reset, store
--      segment, year format), so the two read alike; a client with no PO row
--      gets the numbering defaults. An existing CPO row is never touched.
--
-- Additive and idempotent, replayed into every tenant schema. No document is
-- changed: every PO raised before this keeps its type and number.
-- ---------------------------------------------------------------------------
DO $mig$
DECLARE
  schema_rec RECORD;
BEGIN
  FOR schema_rec IN
    SELECT schema_name FROM information_schema.schemata WHERE schema_name LIKE 'tenant\_%' ESCAPE '\'
  LOOP
    IF EXISTS (SELECT 1 FROM information_schema.tables
                WHERE table_schema = schema_rec.schema_name AND table_name = 'doctype_fields') THEN
      EXECUTE format($sql$
        UPDATE %I.doctype_fields
           SET options = options || ',' || $1
         WHERE doctype_name = 'PurchaseOrder' AND fieldname = 'po_kind'
           AND COALESCE(options, '') <> ''
           AND (',' || options || ',') NOT LIKE ('%%,' || $1 || ',%%')
      $sql$, schema_rec.schema_name) USING 'Company use';
    END IF;

    IF EXISTS (SELECT 1 FROM information_schema.tables
                WHERE table_schema = schema_rec.schema_name AND table_name = 'prefix_configs') THEN
      EXECUTE format($sql$
        INSERT INTO %I.prefix_configs (doc_type, prefix, separator, padding_width, reset_frequency, include_store, year_format, year_position)
        SELECT 'CPO', 'CPO', separator, padding_width, reset_frequency, include_store, year_format, year_position
          FROM %I.prefix_configs WHERE doc_type = 'PO'
        ON CONFLICT (doc_type) DO NOTHING
      $sql$, schema_rec.schema_name, schema_rec.schema_name);
      EXECUTE format($sql$
        INSERT INTO %I.prefix_configs (doc_type, prefix, separator, padding_width, reset_frequency, include_store)
        VALUES ('CPO', 'CPO', '/', 6, 'ANNUAL', TRUE)
        ON CONFLICT (doc_type) DO NOTHING
      $sql$, schema_rec.schema_name);
    END IF;
  END LOOP;
END
$mig$;
