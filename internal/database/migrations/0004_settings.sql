CREATE TABLE app_settings (
    id SMALLINT PRIMARY KEY DEFAULT 1,
    ip_source TEXT NOT NULL DEFAULT 'HTTP_X_FORWARDED_FOR',
    code_min_length INT NOT NULL DEFAULT 6,
    code_max_length INT NOT NULL DEFAULT 6,
    code_digits BOOLEAN NOT NULL DEFAULT true,
    code_uppercase BOOLEAN NOT NULL DEFAULT false,
    code_lowercase BOOLEAN NOT NULL DEFAULT true,
    code_filter TEXT NOT NULL DEFAULT '',
    record_orphans BOOLEAN NOT NULL DEFAULT true,
    default_redirect_status INT NOT NULL DEFAULT 302,
    redis_max_memory_mb INT NOT NULL DEFAULT 0,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT app_settings_single_row CHECK (id = 1),
    CONSTRAINT app_settings_redirect_status CHECK (default_redirect_status IN (301, 302, 307, 308)),
    CONSTRAINT app_settings_redis_memory CHECK (redis_max_memory_mb >= 0),
    CONSTRAINT app_settings_lengths CHECK (
        code_min_length BETWEEN 1 AND 64
        AND code_max_length BETWEEN 1 AND 64
        AND code_min_length <= code_max_length
    )
);

INSERT INTO app_settings (id) VALUES (1);
