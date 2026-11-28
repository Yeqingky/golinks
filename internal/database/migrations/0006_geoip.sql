ALTER TABLE clicks ADD COLUMN country_code TEXT NOT NULL DEFAULT '';
ALTER TABLE clicks ADD COLUMN country_name TEXT NOT NULL DEFAULT '';

CREATE INDEX clicks_missing_geo_idx ON clicks (id) WHERE country_code = '';
CREATE INDEX clicks_country_clicked_idx ON clicks (country_code, clicked_at DESC) WHERE country_code <> '';

CREATE TABLE geoip_database (
    id SMALLINT PRIMARY KEY,
    filename TEXT NOT NULL,
    data BYTEA NOT NULL,
    uploaded_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT geoip_database_single_row CHECK (id = 1)
);
