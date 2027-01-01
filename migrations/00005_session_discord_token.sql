-- +goose Up
ALTER TABLE sessions
    ADD COLUMN discord_access_token     TEXT,
    ADD COLUMN discord_refresh_token    TEXT,
    ADD COLUMN discord_token_expires_at TIMESTAMPTZ;

-- +goose Down
ALTER TABLE sessions
    DROP COLUMN IF EXISTS discord_token_expires_at,
    DROP COLUMN IF EXISTS discord_refresh_token,
    DROP COLUMN IF EXISTS discord_access_token;
