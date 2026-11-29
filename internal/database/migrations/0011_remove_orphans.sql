DROP TABLE IF EXISTS orphan_requests;

ALTER TABLE app_settings
    DROP COLUMN IF EXISTS record_orphans,
    DROP COLUMN IF EXISTS orphan_retention_days;
