-- ---------------------------------------------------------------------------
-- 556.6 (owner, 2026-12-16: workflows per module - "when, which mechanism,
-- which channel, mail, template"): workflows.
--
-- Workflow (a master) is one line of "when this happens, if it fits, do
-- that". It is written only by SaveWorkflow, by a role that sees the records.
-- WorkflowTask (a master) is work a workflow put in a role's inbox.
--
-- workflow_records remembers which records fit a workflow now, so it acts
-- once when a record comes to fit and not again until it has left.
-- workflow_runs is the log: what was sent, what was not and why.
--
-- New and empty: no workflow is on until someone makes one. Safe to run twice.
-- ---------------------------------------------------------------------------
INSERT INTO tenant_default.doctype_meta (name, module, module_key, document_type) VALUES
('Workflow', 'Core', 'core', 'Master'),
('WorkflowTask', 'Core', 'core', 'Master')
ON CONFLICT (name) DO NOTHING;

INSERT INTO tenant_default.doctype_fields
    (doctype_name, fieldname, label, fieldtype, mandatory, options, display_order) VALUES
('Workflow', 'code', 'Workflow', 'Data', TRUE, NULL, 1),
('Workflow', 'name', 'Name', 'Data', TRUE, NULL, 2),
('Workflow', 'doctype', 'Record', 'Data', TRUE, NULL, 3),
('Workflow', 'when', 'When', 'Select', TRUE, 'Reaches,Is added,On a schedule', 4),
('Workflow', 'field', 'Field', 'Data', FALSE, NULL, 5),
('Workflow', 'value', 'Value', 'Data', FALSE, NULL, 6),
('Workflow', 'if', 'If', 'Text', FALSE, NULL, 7),
('Workflow', 'do', 'Do', 'Select', TRUE, 'Make a task,Send an email,Call a web address', 8),
('Workflow', 'status', 'Status', 'Select', TRUE, 'Active,Inactive', 9),
('Workflow', 'last_run_at', 'Last run', 'Data', FALSE, NULL, 10),
('Workflow', 'last_result', 'Last result', 'Data', FALSE, NULL, 11),
('WorkflowTask', 'code', 'Task', 'Data', TRUE, NULL, 1),
('WorkflowTask', 'title', 'Title', 'Data', TRUE, NULL, 2),
('WorkflowTask', 'detail', 'Detail', 'Text', FALSE, NULL, 3),
('WorkflowTask', 'role', 'For', 'Data', TRUE, NULL, 4),
('WorkflowTask', 'location', 'Location', 'Data', FALSE, NULL, 5),
('WorkflowTask', 'record_type', 'Record type', 'Data', FALSE, NULL, 6),
('WorkflowTask', 'record_id', 'Record', 'Data', FALSE, NULL, 7),
('WorkflowTask', 'workflow', 'Workflow', 'Data', FALSE, NULL, 8),
('WorkflowTask', 'status', 'Status', 'Select', TRUE, 'Open,Done', 9),
('WorkflowTask', 'done_by', 'Done by', 'Data', FALSE, NULL, 10),
('WorkflowTask', 'done_at', 'Done at', 'Data', FALSE, NULL, 11)
ON CONFLICT (doctype_name, fieldname) DO NOTHING;

-- A workflow can send records out, so only Super Admin writes one until an
-- administrator grants it. A task is read in the inbox by the role it is for.
INSERT INTO tenant_default.role_permissions
    (role, doctype_name, allow_read, allow_create, allow_update, allow_delete) VALUES
('Super Admin', 'Workflow',     TRUE, TRUE,  TRUE,  TRUE),
('Super Admin', 'WorkflowTask', TRUE, FALSE, FALSE, FALSE)
ON CONFLICT (role, doctype_name) DO NOTHING;

DO $mig$
DECLARE
  schema_rec RECORD;
BEGIN
  FOR schema_rec IN
    SELECT schema_name FROM information_schema.schemata WHERE schema_name LIKE 'tenant\_%' ESCAPE '\'
  LOOP
    IF to_regclass(format('%I.doctype_meta', schema_rec.schema_name)) IS NULL THEN
      CONTINUE;
    END IF;

    EXECUTE format($sql$
      CREATE TABLE IF NOT EXISTS %I.workflow_records (
        workflow   TEXT       NOT NULL,
        record_id  TEXT       NOT NULL,
        inside     BOOLEAN    NOT NULL,
        at         TIMESTAMP  NOT NULL DEFAULT LOCALTIMESTAMP,
        PRIMARY KEY (workflow, record_id)
      )
    $sql$, schema_rec.schema_name);

    EXECUTE format($sql$
      CREATE TABLE IF NOT EXISTS %I.workflow_runs (
        id          TEXT       PRIMARY KEY,
        workflow    TEXT       NOT NULL,
        name        TEXT       NOT NULL DEFAULT '',
        action      TEXT       NOT NULL DEFAULT '',
        doctype     TEXT       NOT NULL DEFAULT '',
        status      TEXT       NOT NULL,
        records     TEXT[]     NOT NULL DEFAULT '{}',
        note        TEXT       NOT NULL DEFAULT '',
        attempts    INTEGER    NOT NULL DEFAULT 0,
        job_id      TEXT       NOT NULL DEFAULT '',
        created_at  TIMESTAMP  NOT NULL DEFAULT LOCALTIMESTAMP,
        done_at     TIMESTAMP
      )
    $sql$, schema_rec.schema_name);

    EXECUTE format($sql$
      CREATE INDEX IF NOT EXISTS idx_workflow_runs_created ON %I.workflow_runs (created_at)
    $sql$, schema_rec.schema_name);

    EXECUTE format($sql$
      CREATE INDEX IF NOT EXISTS idx_workflow_runs_open ON %I.workflow_runs (status, workflow)
       WHERE status IN ('Collecting', 'Waiting')
    $sql$, schema_rec.schema_name);

    EXECUTE format($sql$
      CREATE INDEX IF NOT EXISTS idx_documents_workflow_task_open
        ON %I.documents ((data->>'role'), created_at)
       WHERE doctype = 'WorkflowTask' AND status = 'Open' AND deleted_at IS NULL
    $sql$, schema_rec.schema_name);

    IF schema_rec.schema_name <> 'tenant_default' THEN
      EXECUTE format($sql$
        INSERT INTO %I.doctype_meta (name, module, module_key, document_type)
        SELECT name, module, module_key, document_type
          FROM tenant_default.doctype_meta WHERE name IN ('Workflow', 'WorkflowTask')
        ON CONFLICT (name) DO NOTHING
      $sql$, schema_rec.schema_name);

      EXECUTE format($sql$
        INSERT INTO %I.doctype_fields
          (doctype_name, fieldname, label, fieldtype, mandatory, options, display_order)
        SELECT doctype_name, fieldname, label, fieldtype, mandatory, options, display_order
          FROM tenant_default.doctype_fields WHERE doctype_name IN ('Workflow', 'WorkflowTask')
        ON CONFLICT (doctype_name, fieldname) DO NOTHING
      $sql$, schema_rec.schema_name);

      EXECUTE format($sql$
        INSERT INTO %I.role_permissions
          (role, doctype_name, allow_read, allow_create, allow_update, allow_delete)
        SELECT role, doctype_name, allow_read, allow_create, allow_update, allow_delete
          FROM tenant_default.role_permissions WHERE doctype_name IN ('Workflow', 'WorkflowTask')
        ON CONFLICT (role, doctype_name) DO NOTHING
      $sql$, schema_rec.schema_name);
    END IF;
  END LOOP;
END
$mig$;
