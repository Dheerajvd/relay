CREATE TABLE job_attempts (
    id UUID PRIMARY KEY,
    job_id UUID NOT NULL REFERENCES jobs(id) ON DELETE CASCADE,
    attempt_number INTEGER NOT NULL CHECK (attempt_number > 0),
    worker_id TEXT,
    status TEXT NOT NULL CHECK (status IN ('PROCESSING','SUCCEEDED','RETRY_WAIT','FAILED','CANCELLED')),
    started_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    finished_at TIMESTAMPTZ,
    error_code TEXT,
    error_message TEXT,
    duration_ms BIGINT CHECK (duration_ms IS NULL OR duration_ms >= 0),
    CONSTRAINT job_attempts_job_attempt_uq UNIQUE(job_id, attempt_number)
);

CREATE INDEX job_attempts_job_id_started_at_idx ON job_attempts(job_id, started_at DESC);