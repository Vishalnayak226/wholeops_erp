-- ---------------------------------------------------------------------------
-- 556.13 and 556.17 (owner, 2026-12-17: "Yes to above"): a workflow can also
-- leave a file on an SFTP server and publish items to a channel.
--
-- Only the list of choices grows; no saved workflow changes. Safe to run twice.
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
      UPDATE %I.doctype_fields
         SET options = 'Make a task,Send an email,Call a web address,Send by SFTP,Publish to a channel'
       WHERE doctype_name = 'Workflow' AND fieldname = 'do' AND options = 'Make a task,Send an email,Call a web address'
    $sql$, schema_rec.schema_name);
  END LOOP;
END
$mig$;
