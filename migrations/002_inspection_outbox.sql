\connect inspection_db

CREATE TABLE IF NOT EXISTS inspection_outbox (
    inspection_id BIGINT PRIMARY KEY REFERENCES inspections(id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    published_at TIMESTAMPTZ
);