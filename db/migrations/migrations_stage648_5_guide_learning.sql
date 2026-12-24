-- ---------------------------------------------------------------------------
-- Items 648.4 and 648.5 - what Guide learns, and where a live guide stopped.
--
-- guide_signals: one row per outcome (a choice used, a guide finished or left,
-- words Guide could not read). It names what was chosen by its fixed id, never
-- what was typed; words it could not read are kept with names and numbers
-- taken out (engines/guide_learning.go). Swept after
-- platform.guide_signal_days.
-- guide_progress: one row per person and key (a guide in progress, the
-- first-week list, their own choice about learning). Bounded by the number of
-- guides.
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
      CREATE TABLE IF NOT EXISTS %I.guide_signals (
        id          BIGSERIAL PRIMARY KEY,
        user_id     VARCHAR(255) NOT NULL,
        role        VARCHAR(100) NOT NULL DEFAULT '',
        kind        VARCHAR(20) NOT NULL,
        target      VARCHAR(120) NOT NULL DEFAULT '',
        step        VARCHAR(60) NOT NULL DEFAULT '',
        screen      VARCHAR(120) NOT NULL DEFAULT '',
        detail      VARCHAR(200) NOT NULL DEFAULT '',
        version     INTEGER NOT NULL DEFAULT 0,
        created_at  TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
      )
    $sql$, schema_rec.schema_name);
    EXECUTE format('CREATE INDEX IF NOT EXISTS guide_signals_when ON %I.guide_signals (created_at)', schema_rec.schema_name);
    EXECUTE format('CREATE INDEX IF NOT EXISTS guide_signals_who ON %I.guide_signals (user_id, created_at)', schema_rec.schema_name);
    EXECUTE format('CREATE INDEX IF NOT EXISTS guide_signals_role ON %I.guide_signals (role, kind, target)', schema_rec.schema_name);

    EXECUTE format($sql$
      CREATE TABLE IF NOT EXISTS %I.guide_progress (
        user_id     VARCHAR(255) NOT NULL,
        key         VARCHAR(120) NOT NULL,
        data        JSONB NOT NULL DEFAULT '{}'::jsonb,
        updated_at  TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
        PRIMARY KEY (user_id, key)
      )
    $sql$, schema_rec.schema_name);
  END LOOP;
END
$mig$;
