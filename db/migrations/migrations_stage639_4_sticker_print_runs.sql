-- ---------------------------------------------------------------------------
-- Item 639.4 - a long sticker run resumes where it stopped.
--
-- A run of more labels than one part (the browser sends a long run in small
-- parts) keeps one row here, keyed by its print request's key (the key the
-- sticker history already carries, 55.19). done_labels only ever grows as
-- PrintBridge takes each part; a run whose done_labels is below total_labels
-- is Unfinished on Sticker Printing, where Resume sends request_body again
-- with the same key (so the history is written once) and prints from the
-- next label. A finished or discarded run is never sent again by itself.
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
      WHERE table_schema = schema_rec.schema_name AND table_name = 'sticker_print_log');

    EXECUTE format($sql$
      CREATE TABLE IF NOT EXISTS %I.sticker_print_runs (
        request_key   VARCHAR(80) PRIMARY KEY,
        printed_by    VARCHAR(255) NOT NULL,
        title         VARCHAR(200) NOT NULL DEFAULT '',
        printer_code  VARCHAR(100) NOT NULL DEFAULT '',
        request_body  JSONB NOT NULL DEFAULT '{}'::jsonb,
        total_labels  INTEGER NOT NULL DEFAULT 0,
        done_labels   INTEGER NOT NULL DEFAULT 0,
        status        VARCHAR(20) NOT NULL DEFAULT 'Printing',
        created_at    TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
        updated_at    TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
      )
    $sql$, schema_rec.schema_name);
    EXECUTE format('CREATE INDEX IF NOT EXISTS sticker_print_runs_open ON %I.sticker_print_runs (printed_by, updated_at DESC) WHERE status = ''Printing''', schema_rec.schema_name);
  END LOOP;
END
$mig$;
