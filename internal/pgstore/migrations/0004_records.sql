-- Records delivered to a route's output sink, kept for routes that opt in (records: block). Keyed
-- by route, schema and record ID: the schema is the route's first contract ID ('' when the route
-- declares none), and the record ID is the message correlation ID, which changes with each version
-- of a source record. A repeat delivery of the same version is ignored, not stored twice.
CREATE TABLE records (
    route            text        NOT NULL,
    schema_name      text        NOT NULL DEFAULT '',
    record_id        text        NOT NULL,
    route_version    text        NOT NULL DEFAULT '',
    contract_version text        NOT NULL DEFAULT '',
    headers          jsonb       NOT NULL DEFAULT '{}',
    body             jsonb       NOT NULL,
    ingested_at      timestamptz NOT NULL,
    expires_at       timestamptz NOT NULL,
    PRIMARY KEY (route, schema_name, record_id)
);

-- Listing a route's records in ingestion order, and purging expired rows.
CREATE INDEX records_by_route_time ON records (route, schema_name, ingested_at);
CREATE INDEX records_by_expiry ON records (expires_at);
