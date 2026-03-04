CREATE TABLE updates (
    id UUID PRIMARY KEY,
    code TEXT NOT NULL,
    status TEXT NOT NULL,
    quote TEXT NOT NULL,
    created_at TIMESTAMP NOT NULL,
    finished_at TIMESTAMP NOT NULL
);

CREATE INDEX idx_updates_code_status_finished_desc
    ON updates (code, status, finished_at DESC);