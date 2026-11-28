CREATE TABLE links (
    id BIGSERIAL PRIMARY KEY,
    domain_id BIGINT NOT NULL REFERENCES domains(id) ON DELETE RESTRICT,
    code TEXT NOT NULL,
    url TEXT NOT NULL,
    title TEXT NOT NULL,
    tags TEXT[] NOT NULL DEFAULT '{}',
    starts_at TIMESTAMPTZ,
    expires_at TIMESTAMPTZ,
    max_clicks BIGINT,
    redirect_status INT,
    forward_query BOOLEAN NOT NULL DEFAULT false,
    allow_indexing BOOLEAN NOT NULL DEFAULT false,
    click_count BIGINT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT links_code_key UNIQUE (code),
    CONSTRAINT links_time_window CHECK (starts_at IS NULL OR expires_at IS NULL OR starts_at < expires_at),
    CONSTRAINT links_max_clicks CHECK (max_clicks IS NULL OR max_clicks > 0),
    CONSTRAINT links_redirect_status CHECK (redirect_status IS NULL OR redirect_status IN (301, 302, 307, 308)),
    CONSTRAINT links_tags_limit CHECK (cardinality(tags) <= 10)
);

CREATE INDEX links_domain_id_idx ON links (domain_id);
CREATE INDEX links_created_at_idx ON links (created_at DESC, id DESC);
CREATE INDEX links_indexable_idx ON links (domain_id) WHERE allow_indexing;

CREATE TABLE clicks (
    id BIGSERIAL PRIMARY KEY,
    link_id BIGINT NOT NULL REFERENCES links(id) ON DELETE CASCADE,
    clicked_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    referer TEXT NOT NULL DEFAULT '',
    user_agent TEXT NOT NULL DEFAULT '',
    ip TEXT NOT NULL DEFAULT ''
);

CREATE INDEX clicks_link_clicked_idx ON clicks (link_id, clicked_at DESC);
CREATE INDEX clicks_clicked_idx ON clicks (clicked_at DESC);
