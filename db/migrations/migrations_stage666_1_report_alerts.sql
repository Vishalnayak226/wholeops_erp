-- 666.1: a scheduled report can wait for a condition: the column to watch,
-- the test and the value (engines/report_alerts.go). Blank = sends every time,
-- as every schedule made before this does. Additive and safe to run twice.
INSERT INTO tenant_default.doctype_fields (doctype_name, fieldname, label, fieldtype, mandatory, options, display_order) VALUES
('ScheduledReport', 'alert_op', 'Condition', 'Select', FALSE, 'Any row,Over,Under,Is,Is not,Contains', 14),
('ScheduledReport', 'alert_column', 'Column', 'Data', FALSE, NULL, 15),
('ScheduledReport', 'alert_value', 'Value', 'Data', FALSE, NULL, 16)
ON CONFLICT (doctype_name, fieldname) DO NOTHING;
