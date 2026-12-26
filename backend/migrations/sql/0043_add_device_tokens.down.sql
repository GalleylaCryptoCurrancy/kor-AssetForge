-- Revert device tokens for mobile push notifications (#485)
DROP INDEX IF EXISTS idx_device_tokens_user_id;
DROP INDEX IF EXISTS idx_device_tokens_token;
DROP TABLE IF EXISTS device_tokens;
