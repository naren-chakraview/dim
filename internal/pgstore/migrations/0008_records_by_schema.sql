-- aggregate_records and query_records (M11.4) read every kept record of one schema, across routes. The
-- primary key and records_by_route_time both start with the route, so neither serves that.
CREATE INDEX records_by_schema ON records (schema_name, expires_at);
