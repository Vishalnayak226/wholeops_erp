-- Item 617.3: what a role is given or refused by itself, beside its record
-- types (role_permissions): one screen, one report or one right.
--   screen:<sidebar id>   report:<report id>   right:<right>
-- No row means the item follows the role's record types and template, as it did
-- before this table, so no existing role changes. The three allow_ columns are
-- what a ticked screen may do on its own records.
-- One new table in every client; no business row is touched.
DO $mig$
DECLARE
  schema_rec RECORD;
BEGIN
  FOR schema_rec IN
    SELECT schema_name FROM information_schema.schemata WHERE schema_name LIKE 'tenant\_%' ESCAPE '\'
  LOOP
    IF NOT EXISTS (SELECT 1 FROM information_schema.tables
                    WHERE table_schema = schema_rec.schema_name AND table_name = 'users') THEN
      CONTINUE;
    END IF;
    EXECUTE format($sql$
      CREATE TABLE IF NOT EXISTS %I.role_access (
        role         VARCHAR(100) NOT NULL,
        item         VARCHAR(160) NOT NULL,
        allowed      BOOLEAN      NOT NULL,
        allow_create BOOLEAN      NOT NULL DEFAULT FALSE,
        allow_update BOOLEAN      NOT NULL DEFAULT FALSE,
        allow_delete BOOLEAN      NOT NULL DEFAULT FALSE,
        PRIMARY KEY (role, item)
      )
    $sql$, schema_rec.schema_name);
  END LOOP;
END
$mig$;
