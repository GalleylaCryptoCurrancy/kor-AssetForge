CREATE TABLE IF NOT EXISTS asset_events (
    id BIGSERIAL PRIMARY KEY,
    event_id VARCHAR(36) NOT NULL UNIQUE,
    asset_id BIGINT NOT NULL,
    event_type VARCHAR(64) NOT NULL,
    event_version INTEGER NOT NULL DEFAULT 1,
    payload TEXT NOT NULL,
    actor_user_id BIGINT,
    correlation_id VARCHAR(36),
    sequence BIGINT NOT NULL,
    occurred_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT uq_asset_events_asset_sequence UNIQUE (asset_id, sequence)
);

CREATE INDEX IF NOT EXISTS idx_asset_events_asset_id ON asset_events(asset_id);
CREATE INDEX IF NOT EXISTS idx_asset_events_type ON asset_events(event_type);
CREATE INDEX IF NOT EXISTS idx_asset_events_occurred_at ON asset_events(occurred_at);
