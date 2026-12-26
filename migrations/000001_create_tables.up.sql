CREATE TABLE jobs (
    id                UUID PRIMARY KEY,
    reference_url     TEXT NOT NULL,
    alternative_url   TEXT NOT NULL DEFAULT '',
    allow_alternative BOOLEAN NOT NULL DEFAULT FALSE,
    shape             JSON NOT NULL,
    auto_shape        BOOLEAN NOT NULL DEFAULT FALSE,
    item_limit        INT NOT NULL CHECK (item_limit > 0),
    status            TEXT NOT NULL DEFAULT 'queued' CHECK (status IN (
        'queued', 'probing', 'crawling', 'completed', 'partial', 'failed', 'cancelled'
    )),
    source_name       TEXT NOT NULL DEFAULT '',
    source_url        TEXT NOT NULL DEFAULT '',
    alternative_used  BOOLEAN NOT NULL DEFAULT FALSE,
    blocked           BOOLEAN NOT NULL DEFAULT FALSE,
    block_reason      TEXT NOT NULL DEFAULT '',
    message           TEXT NOT NULL DEFAULT '',
    attempts          INT NOT NULL DEFAULT 0,
    client_ip         TEXT NOT NULL,
    heartbeat_at      TIMESTAMPTZ,
    created_at        TIMESTAMPTZ NOT NULL DEFAULT now(),
    finished_at       TIMESTAMPTZ
);

CREATE INDEX jobs_active_idx ON jobs (created_at) WHERE status IN ('queued', 'probing', 'crawling');
CREATE INDEX jobs_client_idx ON jobs (client_ip, created_at);
CREATE INDEX jobs_created_idx ON jobs (created_at);

CREATE TABLE job_items (
    id             BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    job_id         UUID NOT NULL REFERENCES jobs (id) ON DELETE CASCADE,
    url            TEXT NOT NULL,
    status         TEXT NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'done', 'failed')),
    data           JSON,
    missing_fields JSONB NOT NULL DEFAULT '[]',
    error          TEXT NOT NULL DEFAULT '',
    fetched_at     TIMESTAMPTZ,
    UNIQUE (job_id, url)
);

CREATE INDEX job_items_status_idx ON job_items (job_id, status, id);
