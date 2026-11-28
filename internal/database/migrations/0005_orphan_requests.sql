CREATE TABLE orphan_requests (
    id BIGSERIAL PRIMARY KEY,
    domain_id BIGINT REFERENCES domains(id) ON DELETE SET NULL,
    host TEXT NOT NULL,
    path TEXT NOT NULL,
    status_code INT NOT NULL,
    ip TEXT NOT NULL DEFAULT '',
    referer TEXT NOT NULL DEFAULT '',
    user_agent TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX orphan_requests_created_at_idx ON orphan_requests (created_at DESC);
