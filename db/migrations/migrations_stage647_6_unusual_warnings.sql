-- ---------------------------------------------------------------------------
-- Item 647.6 (ask 647): advice that is scored. unusual_warnings holds one row
-- per kind of "Save anyway?" warning a person was shown and what they answered
-- (engines/unusual_warnings.go), never the value itself. The other advice
-- (reorder lines, transfers, markdown drafts) already keeps its own answer.
-- Swept after platform.unusual_warning_days.
--
-- Additive and idempotent, replayed into every tenant schema.
-- ---------------------------------------------------------------------------
DO $mig$
DECLARE
  schema_rec RECORD;
BEGIN
  FOR schema_rec IN
    SELECT schema_name FROM information_schema.schemata WHERE schema_name LIKE 'tenant\_%' ESCAPE '\'
  LOOP
    CONTINUE WHEN NOT EXISTS (
      SELECT 1 FROM information_schema.tables
      WHERE table_schema = schema_rec.schema_name AND table_name = 'documents');

    EXECUTE format($sql$
      CREATE TABLE IF NOT EXISTS %I.unusual_warnings (
        id           BIGSERIAL PRIMARY KEY,
        ask_id       VARCHAR(80) NOT NULL,
        doctype      VARCHAR(100) NOT NULL,
        field        VARCHAR(60) NOT NULL,
        document_id  VARCHAR(255) NOT NULL DEFAULT '',
        user_id      VARCHAR(255) NOT NULL,
        answer       VARCHAR(10) NOT NULL DEFAULT '',
        shown_at     TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
        answered_at  TIMESTAMPTZ
      )
    $sql$, schema_rec.schema_name);
    EXECUTE format('CREATE INDEX IF NOT EXISTS unusual_warnings_ask ON %I.unusual_warnings (ask_id)', schema_rec.schema_name);
    EXECUTE format('CREATE INDEX IF NOT EXISTS unusual_warnings_kind ON %I.unusual_warnings (doctype, field, shown_at)', schema_rec.schema_name);
    EXECUTE format('CREATE INDEX IF NOT EXISTS unusual_warnings_when ON %I.unusual_warnings (shown_at)', schema_rec.schema_name);
  END LOOP;
END
$mig$;
