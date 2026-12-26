-- ---------------------------------------------------------------------------
-- Ask 663.5 and 663.6 (user, 2026-12-25; Enterprise Offer Management BRD §16,
-- §22): how offers combine, and what one may cost.
--
--   * Offer.offer_group: offers of one group never meet on an item; the
--     customer gets the best of them. Blank: no group.
--   * Offer.discount_on: a % is taken on the full price (blank, as before) or
--     on what the offers before it left.
--   * Offer.budget_amount: the most the offer may give in total. Blank: no
--     limit.
--   * Offer.keep_margin_pct: the margin an item must keep above its cost.
--     Blank: no floor. 0: never below cost.
--
-- engines/pos_offer_combine.go and pos_offer_limits.go read them. Additive and
-- safe to run twice. No Offer document is touched.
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
      SELECT 'Offer', v.fieldname, v.label, v.fieldtype, FALSE, v.options, v.display_order
        FROM (VALUES
          ('offer_group', 'Group (best one wins)', 'Data', NULL, 60),
          ('discount_on', '%% taken on', 'Select', 'Full price,What is left', 61),
          ('budget_amount', 'Budget (Rs)', 'Number', NULL, 62),
          ('keep_margin_pct', 'Keep margin %%', 'Number', NULL, 63)
        ) AS v(fieldname, label, fieldtype, options, display_order)
       WHERE EXISTS (SELECT 1 FROM %I.doctype_fields f WHERE f.doctype_name = 'Offer')
      ON CONFLICT (doctype_name, fieldname) DO NOTHING
    $sql$, schema_rec.schema_name, schema_rec.schema_name);
  END LOOP;
END
$mig$;
