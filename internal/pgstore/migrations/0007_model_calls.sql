-- Model calls avoided (M9.1). A successful function call is recorded per correlation ID, so the
-- harness can report model calls it skipped only for a call that actually worked. A report is kept
-- once per (module, correlation ID); the first report stands.
CREATE TABLE function_successes (
    module_hash    text        NOT NULL REFERENCES function_modules(hash),
    correlation_id text        NOT NULL,
    succeeded_at   timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (module_hash, correlation_id)
);

CREATE INDEX function_successes_succeeded_at ON function_successes (succeeded_at);

CREATE TABLE model_call_reports (
    module_hash    text        NOT NULL REFERENCES function_modules(hash),
    correlation_id text        NOT NULL,
    count          bigint      NOT NULL CHECK (count >= 1),
    reported_at    timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (module_hash, correlation_id)
);
