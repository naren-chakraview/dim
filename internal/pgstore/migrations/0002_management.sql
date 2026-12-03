-- Management API (M8.2). A connection can be disabled without being deleted.
ALTER TABLE connections ADD COLUMN disabled boolean NOT NULL DEFAULT false;

-- A route can be disabled through the management API. Disabled persists across file loads.
ALTER TABLE route_status DROP CONSTRAINT route_status_state_check;
ALTER TABLE route_status ADD CONSTRAINT route_status_state_check
    CHECK (state IN ('active', 'stopped', 'disabled'));
