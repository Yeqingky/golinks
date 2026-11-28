ALTER TABLE app_settings
    ADD COLUMN orphan_retention_days INT NOT NULL DEFAULT 14;

ALTER TABLE app_settings
    ADD CONSTRAINT app_settings_orphan_retention
    CHECK (orphan_retention_days BETWEEN 1 AND 3650);
