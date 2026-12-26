-- ---------------------------------------------------------------------------
-- Ask 663.8 (user, 2026-12-25; Enterprise Offer Management BRD §17, §19):
-- offers for a way of paying.
--
--   * Offer.pay_modes: the ways of paying an offer is for, with commas - Cash,
--     Card, UPI, the client's own tenders (HDFC Card), Gift Card, Advance,
--     Store Credit or Exchange. Blank: any way, as before.
--
-- The choice of gifts needs no field: a Gift With Purchase offer now reads
-- Offer.get_list too. engines/pos_offer_payment.go and pos_offer_gifts.go
-- read them. Additive and safe to run twice. No Offer document is touched.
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
      SELECT 'Offer', 'pay_modes', 'Paid by (blank = any)', 'Data', FALSE, NULL, 64
       WHERE EXISTS (SELECT 1 FROM %I.doctype_fields f WHERE f.doctype_name = 'Offer')
      ON CONFLICT (doctype_name, fieldname) DO NOTHING
    $sql$, schema_rec.schema_name, schema_rec.schema_name);
  END LOOP;
END
$mig$;
