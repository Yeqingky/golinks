ALTER TABLE app_settings
    ALTER COLUMN redis_max_memory_mb SET DEFAULT 200;

UPDATE app_settings
SET redis_max_memory_mb = 200
WHERE redis_max_memory_mb = 0;
