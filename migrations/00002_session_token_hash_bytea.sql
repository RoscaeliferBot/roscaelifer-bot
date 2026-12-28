-- +goose Up
ALTER TABLE sessions
    ALTER COLUMN token_hash TYPE BYTEA USING decode(token_hash, 'hex');

-- +goose Down
ALTER TABLE sessions
    ALTER COLUMN token_hash TYPE TEXT USING encode(token_hash, 'hex');
