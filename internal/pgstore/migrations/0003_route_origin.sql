-- Where a route's current definition came from. 'file': the YAML route file (a file load stops
-- a file route it no longer lists). 'api': the management API wrote it, so no file load stops it.
ALTER TABLE route_status ADD COLUMN origin text NOT NULL DEFAULT 'file'
    CHECK (origin IN ('file', 'api'));
