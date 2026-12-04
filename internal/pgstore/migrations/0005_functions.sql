-- The function registry (M9.1). Module bytes are content-addressed: one row per hash, however many
-- versions name it. A version row is immutable: the same name and version with other content is refused.
CREATE TABLE function_modules (
    hash      text        PRIMARY KEY CHECK (hash LIKE 'sha256:%'),
    size      integer     NOT NULL CHECK (size >= 0),
    bytes     bytea       NOT NULL,
    stored_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE functions (
    name       text        PRIMARY KEY,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE function_versions (
    name          text        NOT NULL REFERENCES functions(name),
    version       text        NOT NULL,
    major         integer     NOT NULL,
    minor         integer     NOT NULL,
    patch         integer     NOT NULL,
    scope         text        NOT NULL CHECK (scope IN ('run', 'tenant', 'shared', 'platform')),
    description   text        NOT NULL,
    input_ref     text        NOT NULL,
    output_ref    text        NOT NULL,
    side_effects  text        NOT NULL CHECK (side_effects IN ('pure', 'effectful')),
    risk_class    text        NOT NULL CHECK (risk_class IN ('low', 'medium', 'high')),
    manifest_hash text        NOT NULL,
    module_hash   text        NOT NULL REFERENCES function_modules(hash),
    manifest      jsonb       NOT NULL,
    signer        text        NOT NULL,
    signature     text        NOT NULL,
    stored_at     timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (name, version)
);

CREATE INDEX function_versions_module ON function_versions (module_hash);
CREATE INDEX function_versions_latest ON function_versions (name, major DESC, minor DESC, patch DESC);

-- Usage counters, per exact module. Metadata only: never records or tenant data.
CREATE TABLE function_usage (
    module_hash         text        PRIMARY KEY REFERENCES function_modules(hash),
    name                text        NOT NULL REFERENCES functions(name),
    calls               bigint      NOT NULL DEFAULT 0,
    successes           bigint      NOT NULL DEFAULT 0,
    model_calls_avoided bigint      NOT NULL DEFAULT 0,
    updated_at          timestamptz NOT NULL DEFAULT now()
);

-- A route's pin to one exact module. A newer version never changes a pin; only UpgradePin does.
CREATE TABLE function_pins (
    route       text        NOT NULL,
    name        text        NOT NULL REFERENCES functions(name),
    module_hash text        NOT NULL REFERENCES function_modules(hash),
    pinned_at   timestamptz NOT NULL DEFAULT now(),
    updated_at  timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (route, name)
);

-- The function that produced a record (M9.2 fills it). Nullable: records without a function leave it empty.
ALTER TABLE records ADD COLUMN function_hash text;
