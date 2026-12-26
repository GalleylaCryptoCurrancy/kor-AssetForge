-- Migration 0044: Add composite, foreign key, and timestamp indexes (#476)
-- Prevents full table scans on multi-column WHERE clauses, JOINs, and ORDER BY created_at queries.

-- Asset events (0043)
CREATE INDEX IF NOT EXISTS idx_asset_events_actor_user_id ON asset_events (actor_user_id) WHERE actor_user_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_asset_events_correlation_id ON asset_events (correlation_id) WHERE correlation_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_asset_events_created_at ON asset_events (created_at DESC);
CREATE INDEX IF NOT EXISTS idx_asset_events_asset_type_occurred ON asset_events (asset_id, event_type, occurred_at DESC);

-- Device tokens (0043)
CREATE INDEX IF NOT EXISTS idx_device_tokens_user_platform ON device_tokens (user_id, platform);

-- Payments (0042)
CREATE INDEX IF NOT EXISTS idx_payments_user_created_at ON payments (user_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_payments_status_created_at ON payments (status, created_at DESC);

-- Transactions
CREATE INDEX IF NOT EXISTS idx_transactions_user_created_at ON transactions (user_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_transactions_asset_created_at ON transactions (asset_id, created_at DESC);

-- Assets
CREATE INDEX IF NOT EXISTS idx_assets_owner_status ON assets (owner_id, status);
CREATE INDEX IF NOT EXISTS idx_assets_created_at ON assets (created_at DESC);
