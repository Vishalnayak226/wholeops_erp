-- ---------------------------------------------------------------------------
-- Ask 663.9 (user, 2026-12-25; Enterprise Offer Management BRD §19): offers a
-- vendor pays for.
--
--   * Offer.vendor: the vendor who pays for the offer. Blank: the client does.
--   * Offer.vendor_pays: how - a % of the discount, rupees for each piece, or
--     one fixed amount.
--   * Offer.vendor_rate: the % or the rupees.
--   * Offer.vendor_max_claim: the most the vendor pays. Blank: no limit.
--
-- engines/pos_offer_funding.go reads them for the two vendor claim reports.
-- Nothing is posted. Additive and safe to run twice. No Offer document is
-- touched.
-- ---------------------------------------------------------------------------
DO $mig$
DECLARE
  schema_rec RECORD;
BEGIN
  FOR schema_rec IN
    SELECT schema_name FROM information_schema.schemata WHERE schema_name LIKE 'tenant\_%' ESCAPE '\'
  LOOP
    CONTINUE WHEN to_regclass(format('%I.doctype_fields', schema_rec.schema_name)) IS NULL;

    EXECUTE format($sql$
      INSERT INTO %I.doctype_fields (doctype_name, fieldname, label, fieldtype, mandatory, options, display_order)
      SELECT 'Offer', n.fieldname, n.label, n.fieldtype, FALSE, n.options, n.display_order
        FROM (VALUES
          ('vendor', 'Vendor', 'Link', 'Vendor', 65),
          ('vendor_pays', 'Vendor pays', 'Select', '%% of the discount,Rs per piece,Fixed Rs', 66),
          ('vendor_rate', '%% or Rs', 'Number', NULL, 67),
          ('vendor_max_claim', 'Most they pay (Rs)', 'Number', NULL, 68)
        ) AS n(fieldname, label, fieldtype, options, display_order)
       WHERE EXISTS (SELECT 1 FROM %I.doctype_fields f WHERE f.doctype_name = 'Offer')
      ON CONFLICT (doctype_name, fieldname) DO NOTHING
    $sql$, schema_rec.schema_name, schema_rec.schema_name);
  END LOOP;
END
$mig$;
