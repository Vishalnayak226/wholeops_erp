-- Ask 663.6: an offer that waits for approval is a Draft, then Pending
-- Approval. Only the shipped status list changes; one a client edited stays.
DO $$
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
      UPDATE %I.doctype_fields
         SET options = 'Active,Inactive,Draft,Pending Approval'
       WHERE doctype_name = 'Offer' AND fieldname = 'status' AND options = 'Active,Inactive'
    $sql$, schema_rec.schema_name);
  END LOOP;
END $$;
