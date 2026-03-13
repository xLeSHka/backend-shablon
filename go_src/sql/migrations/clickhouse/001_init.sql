CREATE TABLE IF NOT EXISTS events (
    timestamp DateTime('UTC'),
    event_uuid UUID,
    event_type String,
    event_name String,
    decide_id String,
    experiment_id UUID,
    variant_name String,
    user_id String,
    properties Map(String, String),
    attributed Boolean DEFAULT false,
    created_at DateTime DEFAULT now(),

    INDEX idx_decide_id decide_id TYPE bloom_filter GRANULARITY 1,
    INDEX idx_event_type event_type TYPE set(100) GRANULARITY 1
) ENGINE = MergeTree()
PARTITION BY toYYYYMM(timestamp)
ORDER BY (experiment_id, decide_id, timestamp)
SETTINGS index_granularity = 8192;