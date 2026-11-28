CREATE TABLE admin_account (
    id SMALLINT PRIMARY KEY,
    username TEXT NOT NULL,
    account_password_hash TEXT NOT NULL,
    session_secret TEXT NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT admin_account_single_row CHECK (id = 1)
);
