-- Rollback Migration 0044: Remove composite, foreign key, and timestamp indexes (#476)

DROP INDEX IF EXISTS idx_assets_created_at;
DROP INDEX IF EXISTS idx_assets_owner_status;
DROP INDEX IF EXISTS idx_transactions_asset_created_at;
DROP INDEX IF EXISTS idx_transactions_user_created_at;
DROP INDEX IF EXISTS idx_payments_status_created_at;
DROP INDEX IF EXISTS idx_payments_user_created_at;
DROP INDEX IF EXISTS idx_device_tokens_user_platform;
DROP INDEX IF EXISTS idx_asset_events_asset_type_occurred;
DROP INDEX IF EXISTS idx_asset_events_created_at;
DROP INDEX IF EXISTS idx_asset_events_correlation_id;
DROP INDEX IF EXISTS idx_asset_events_actor_user_id;
