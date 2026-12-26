-- ---------------------------------------------------------------------------
-- Ask 663.2 (user, 2026-12-25): a coupon can give any offer, or a mix of them
-- ("any user can configure what they want in amount or % or item level or mix
-- of any free and discounted").
--
--   * Voucher.discount_type gains Offer; Voucher.offers names the offers the
--     code gives. Such a coupon has no value of its own, so discount_value
--     stops being mandatory (engines/voucher_rules.go still asks for it on a
--     Percentage or Flat coupon).
--   * Offer.coupon_only: Yes means only a coupon opens it. Blank means No.
--   * CouponOnPurchase gains the same choice for the next bill's coupon.
--
-- engines/pos_offer_coupons.go reads them. Options change only while they
-- still equal the shipped list; a re-run changes nothing. No Voucher, Offer
-- or CouponOnPurchase document is touched.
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
      SELECT v.doctype_name, v.fieldname, v.label, v.fieldtype, FALSE, v.options, v.display_order
        FROM (VALUES
          ('Voucher', 'offers', 'Offers it gives', 'Data', NULL, 18),
          ('CouponOnPurchase', 'offers', 'Offers it gives', 'Data', NULL, 15),
          ('Offer', 'coupon_only', 'Only with a coupon', 'Select', 'No,Yes', 59)
        ) AS v(doctype_name, fieldname, label, fieldtype, options, display_order)
       WHERE EXISTS (SELECT 1 FROM %I.doctype_fields f WHERE f.doctype_name = v.doctype_name)
      ON CONFLICT (doctype_name, fieldname) DO NOTHING
    $sql$, schema_rec.schema_name, schema_rec.schema_name);

    EXECUTE format($sql$
      UPDATE %I.doctype_fields SET options = 'Percentage,Flat,Offer'
       WHERE doctype_name = 'Voucher' AND fieldname = 'discount_type' AND options = 'Percentage,Flat'
    $sql$, schema_rec.schema_name);

    EXECUTE format($sql$
      UPDATE %I.doctype_fields SET options = 'Flat,Percentage,Offer'
       WHERE doctype_name = 'CouponOnPurchase' AND fieldname = 'discount_type' AND options = 'Flat,Percentage'
    $sql$, schema_rec.schema_name);

    EXECUTE format($sql$
      UPDATE %I.doctype_fields SET mandatory = FALSE
       WHERE doctype_name IN ('Voucher', 'CouponOnPurchase') AND fieldname = 'discount_value' AND mandatory
    $sql$, schema_rec.schema_name);
  END LOOP;
END
$mig$;
