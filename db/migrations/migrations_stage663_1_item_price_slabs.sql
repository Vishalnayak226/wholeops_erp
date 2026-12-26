-- ---------------------------------------------------------------------------
-- Ask 663.1 (user, 2026-12-25): an automatic discount by the item's own price
-- ("0-500 5%, 500-1000 10%, above 1000 15%, item level").
--
--   * Offer.offer_type gains Item Price Slabs. Its slabs use the slabs field
--     the other slab types have: "0-500=5%; 500-1000=10%; 1000+=15%".
--   * Offer.slab_basis: Each piece (blank means this) or Whole line.
--
-- engines/pos_offer_item_slabs.go reads them. Options change only while they
-- still equal the shipped list; a re-run changes nothing. No Offer document
-- is touched and no offer is switched on.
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
      VALUES ('Offer', 'slab_basis', 'Slab by', 'Select', FALSE, 'Each piece,Whole line', 58)
      ON CONFLICT (doctype_name, fieldname) DO NOTHING
    $sql$, schema_rec.schema_name);

    EXECUTE format($sql$
      UPDATE %I.doctype_fields
         SET options = 'Percentage Off,Flat Off,Item Price Slabs,Buy X Get Y,Buy A Get B,Bundle Price,Spend Slabs,Quantity Slabs,Fixed Price,Combo,Gift With Purchase,Bonus Points'
       WHERE doctype_name = 'Offer' AND fieldname = 'offer_type'
         AND options = 'Percentage Off,Flat Off,Buy X Get Y,Buy A Get B,Bundle Price,Spend Slabs,Quantity Slabs,Fixed Price,Combo,Gift With Purchase,Bonus Points'
    $sql$, schema_rec.schema_name);
  END LOOP;
END
$mig$;
