CREATE TABLE domains (
    id BIGSERIAL PRIMARY KEY,
    host TEXT NOT NULL UNIQUE,
    base_url TEXT,
    not_found_url TEXT,
    invalid_url TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
