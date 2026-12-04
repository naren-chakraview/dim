-- Automatic patch-upgrade attempts (M9.2). A blocked attempt records the failing test, so the route
-- owner can see why a pin did not move. An upgrade records the module the pin moved to.
CREATE TABLE function_upgrade_attempts (
    id           bigserial   PRIMARY KEY,
    route        text        NOT NULL,
    name         text        NOT NULL REFERENCES functions(name),
    from_hash    text        NOT NULL,
    to_hash      text        NOT NULL,
    outcome      text        NOT NULL CHECK (outcome IN ('upgraded', 'blocked')),
    detail       text        NOT NULL DEFAULT '',
    attempted_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX function_upgrade_attempts_route ON function_upgrade_attempts (route, name, attempted_at);
