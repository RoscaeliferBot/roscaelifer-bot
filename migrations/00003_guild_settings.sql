-- +goose Up
CREATE TABLE guild_settings (
    guild_id                BIGINT PRIMARY KEY,
    moderator_role_ids      JSONB       NOT NULL DEFAULT '[]',
    disabled_actions        JSONB       NOT NULL DEFAULT '[]',
    mousetrap_enabled       BOOLEAN     NOT NULL DEFAULT false,
    mousetrap_channel_id    BIGINT,
    long_member_days        INTEGER     NOT NULL DEFAULT 7,
    announcement_channel_id BIGINT,
    booster_role_id         BIGINT,
    socials                 JSONB       NOT NULL DEFAULT '{}',
    updated_by              BIGINT      NOT NULL,
    created_at              TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at              TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- +goose Down
DROP TABLE guild_settings;
