-- Connections: named external systems. Settings hold non-secret values only; a secret is a
-- ${SECRET:...} reference. The write path enforcing that lands with the management API (M8.2).
CREATE TABLE connections (
    name       text PRIMARY KEY CHECK (name <> ''),
    kind       text NOT NULL CHECK (kind <> ''),
    settings   jsonb NOT NULL DEFAULT '{}'::jsonb,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

-- Routes, one row per distinct definition. version increments only when the route's
-- canonical hash changes; version_hash is config.ComputeRouteVersion's SHA-256.
CREATE TABLE routes (
    name         text NOT NULL CHECK (name <> ''),
    version      integer NOT NULL CHECK (version >= 1),
    version_hash text NOT NULL CHECK (length(version_hash) = 64),
    definition   jsonb NOT NULL,
    recorded_at  timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (name, version)
);
-- A route that changes and then changes back gets a new version with a repeated hash, so the hash
-- is indexed for lookup, not unique.
CREATE INDEX routes_name_hash ON routes (name, version_hash);

-- Route status: which version is current, and whether the route is active in its file.
CREATE TABLE route_status (
    route_name      text PRIMARY KEY,
    current_version integer,
    state           text NOT NULL CHECK (state IN ('active', 'stopped')),
    updated_at      timestamptz NOT NULL DEFAULT now(),
    FOREIGN KEY (route_name, current_version) REFERENCES routes (name, version)
);

-- Pull-source state, moved from the SQLite checkpoint file (M7.2 carry-forward). One cursor per
-- source; seen holds the records already emitted for dedupe.
CREATE TABLE source_checkpoints (
    source     text PRIMARY KEY,
    cursor     text NOT NULL,
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE source_seen (
    source    text NOT NULL,
    record_id text NOT NULL,
    modified  text NOT NULL,
    PRIMARY KEY (source, record_id)
);
