-- Initialize PostgreSQL schema for dim cluster coordination
-- Tables for deduplication and lineage tracking across instances

-- Deduplication table: one row per dedup key. This is the schema internal/cluster/dedup.go reads and writes.
CREATE TABLE IF NOT EXISTS dedup_store (
    id SERIAL PRIMARY KEY,
    dedup_key VARCHAR(255) UNIQUE NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    expires_at TIMESTAMP NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_dedup_key ON dedup_store(dedup_key);
CREATE INDEX IF NOT EXISTS idx_expires_at ON dedup_store(expires_at);

-- Lineage table: cluster-wide message lineage (replaces per-instance SQLite)
CREATE TABLE IF NOT EXISTS lineage_records (
    id VARCHAR(36) PRIMARY KEY,
    route_name VARCHAR(255) NOT NULL,
    subject_id VARCHAR(255),
    message_body TEXT,
    message_headers TEXT,
    metadata TEXT,
    route_version VARCHAR(50),
    contract_version VARCHAR(50),
    principal VARCHAR(255),
    retention_policy VARCHAR(100),
    instance_id VARCHAR(50) NOT NULL,  -- Which instance processed this
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    processed_at TIMESTAMP,
    expires_at TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_lineage_subject ON lineage_records(subject_id);
CREATE INDEX IF NOT EXISTS idx_lineage_route ON lineage_records(route_name);
CREATE INDEX IF NOT EXISTS idx_lineage_instance ON lineage_records(instance_id);
CREATE INDEX IF NOT EXISTS idx_lineage_expires ON lineage_records(expires_at);


-- Log entries for monitoring cluster health
CREATE TABLE IF NOT EXISTS cluster_events (
    id SERIAL PRIMARY KEY,
    event_type TEXT,  -- instance_joined, instance_left, dedup_hit, lineage_recorded
    instance_id TEXT NOT NULL,
    timestamp TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    details JSONB
);

CREATE INDEX IF NOT EXISTS idx_cluster_events_instance ON cluster_events(instance_id);
CREATE INDEX IF NOT EXISTS idx_cluster_events_timestamp ON cluster_events(timestamp);

-- Generation table: for coordinating hot reloads across instances
CREATE TABLE IF NOT EXISTS generation_tracker (
    id SERIAL PRIMARY KEY,
    generation_number INTEGER NOT NULL,
    route_name TEXT NOT NULL,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_by TEXT NOT NULL,
    UNIQUE(route_name)
);

CREATE INDEX IF NOT EXISTS idx_generation_route ON generation_tracker(route_name);
