CREATE TABLE IF NOT EXISTS urls (
    id UUID PRIMARY KEY,
    short_code TEXT NOT NULL UNIQUE,
    input_url TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL,
    deleted_at TIMESTAMPTZ
);
